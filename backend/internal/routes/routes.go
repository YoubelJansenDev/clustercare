package routes

import (
	"net/http"
	"time"

	"github.com/clustercare/backend/internal/config"
	"github.com/clustercare/backend/internal/handlers"
	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Dependencies struct {
	Config      *config.Config
	Logger      zerolog.Logger
	RateLimiter *middlewares.RateLimiter
	Auth        *handlers.AuthHandler
	Master       *handlers.MasterHandler
	Tickets      *handlers.TicketHandler
	Renovation   *handlers.RenovationHandler
	LocalStorage *storage.LocalStorage
}

// Setup configures all Gin middlewares and /api/v1 routes.
func Setup(deps Dependencies) *gin.Engine {
	if deps.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middlewares.RequestID())
	r.Use(middlewares.Recovery(deps.Logger))
	r.Use(middlewares.SecurityHeaders(deps.Config.CookieSecure || deps.Config.IsProduction()))
	r.Use(middlewares.CORS(deps.Config.AllowedOrigins))

	// Lightweight health check (does not leak internal details)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.GET("/auth/csrf", middlewares.IssueCSRFToken(deps.Config.CookieSecure, deps.Config.CookieDomain))

	// Local dev signed file endpoint (mounted only when S3/R2 is not configured in non-production)
	if deps.LocalStorage != nil && !deps.Config.IsProduction() {
		api.GET("/local-files/*key", func(c *gin.Context) {
			data, mime, err := deps.LocalStorage.VerifyAndRead(
				c.Param("key"),
				c.Query("exp"),
				c.Query("sig"),
			)
			if err != nil {
				c.JSON(http.StatusForbidden, gin.H{
					"error": gin.H{
						"code":    "FILE_ACCESS_DENIED",
						"message": err.Error(),
					},
				})
				return
			}
			c.Header("X-Content-Type-Options", "nosniff")
			c.Header("Content-Disposition", "inline")
			c.Data(http.StatusOK, mime, data)
		})
	}

	// Public master data for registration & catalog display
	master := api.Group("/master")
	{
		master.GET("/clusters", deps.Master.ListClusters)
		master.GET("/departments", deps.Master.ListDepartments)
		master.GET("/fee-catalog", deps.Master.ListActiveFeeCatalog)
	}

	// Enforce CSRF on all mutating endpoints
	mutating := api.Group("")
	mutating.Use(middlewares.CSRFMiddleware())

	authLimit := deps.RateLimiter.Limit("auth", 5, time.Minute)
	authPublic := mutating.Group("/auth")
	{
		authPublic.POST("/register", authLimit, deps.Auth.Register)
		authPublic.POST("/login", authLimit, deps.Auth.Login)
		authPublic.POST("/forgot-password", authLimit, deps.Auth.ForgotPassword)
		authPublic.POST("/reset-password", authLimit, deps.Auth.ResetPassword)
		authPublic.POST("/logout", deps.Auth.Logout)
	}

	// Authenticated endpoints
	protected := api.Group("")
	protected.Use(middlewares.AuthMiddleware(deps.Config.JWTSecret))
	protected.Use(middlewares.CSRFMiddleware())
	{
		protected.GET("/auth/me", deps.Auth.Me)
		protected.GET("/dashboard/summary", deps.Tickets.Summary)

		// Shared detail & presigned URL endpoints (Anti-IDOR enforced inside service)
		protected.GET("/tickets/:id", deps.Tickets.GetDetail)
		protected.POST("/tickets/:id/attachments", deps.Tickets.UploadAttachment)
		protected.GET("/tickets/:id/attachments/:attachmentId/url", deps.Tickets.GetAttachmentURL)
		protected.GET("/invoices/:id/payment-proof/:proofId/url", deps.Renovation.GetPaymentProofURL)

		// Resident routes
		resident := protected.Group("")
		resident.Use(middlewares.RequireRole(models.RoleResident))
		{
			resident.GET("/tickets", deps.Tickets.ListResident)
			resident.POST("/tickets", deps.Tickets.Create)
			resident.POST("/tickets/:id/confirm", deps.Tickets.Confirm)
			resident.GET("/invoices", deps.Renovation.ListInvoices)
			resident.POST("/invoices/:id/payment-proof", deps.Renovation.UploadPaymentProof)
		}

		// Admin / PIC routes
		admin := protected.Group("/admin")
		admin.Use(middlewares.RequireRole(models.RolePIC))
		{
			admin.GET("/dashboard/summary", deps.Tickets.Summary)
			admin.GET("/tickets", deps.Tickets.ListAdmin)
			admin.PATCH("/tickets/:id/review", deps.Tickets.Review)
			admin.PATCH("/tickets/:id/dispatch", deps.Tickets.Dispatch)
			admin.PATCH("/tickets/:id/complete", deps.Tickets.Complete)
			admin.PATCH("/tickets/:id/reject", deps.Tickets.Reject)
			admin.POST("/tickets/:id/invoice", deps.Renovation.IssueInvoice)

			admin.GET("/fee-catalog", deps.Renovation.ListFeeCatalogAdmin)
			admin.POST("/fee-catalog", deps.Renovation.CreateFeeCatalog)
			admin.PATCH("/fee-catalog/:id", deps.Renovation.UpdateFeeCatalog)

			admin.GET("/invoices", deps.Renovation.ListInvoices)
			admin.PATCH("/invoices/:id/verify", deps.Renovation.VerifyPayment)
		}

		// Department Staff routes
		dept := protected.Group("/department")
		dept.Use(middlewares.RequireRole(models.RoleDepartmentStaff))
		{
			dept.GET("/dashboard/summary", deps.Tickets.Summary)
			dept.GET("/tickets", deps.Tickets.ListDepartment)
			dept.PATCH("/tickets/:id/progress", deps.Tickets.UpdateDepartmentProgress)
			dept.POST("/tickets/:id/work-proof", deps.Tickets.UploadWorkProof)
		}
	}

	return r
}
