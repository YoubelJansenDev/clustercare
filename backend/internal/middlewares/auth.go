package middlewares

import (
	"net/http"

	"github.com/clustercare/backend/internal/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const AuthUserKey = "auth_user"

// AuthUser holds verified identity information injected by AuthMiddleware.
type AuthUser struct {
	ID           uuid.UUID
	Role         string
	DepartmentID *uuid.UUID
	Email        string
	FullName     string
}

// AuthMiddleware verifies the HttpOnly session cookie JWT on every protected request (Security #2, #24).
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := c.Cookie(security.SessionCookieName)
		if err != nil || tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "Sesi Anda belum aktif. Silakan masuk terlebih dahulu.",
				},
			})
			return
		}

		claims, err := security.ParseSessionToken(jwtSecret, tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "INVALID_SESSION",
					"message": "Sesi Anda telah berakhir. Silakan masuk kembali.",
				},
			})
			return
		}

		c.Set(AuthUserKey, AuthUser{
			ID:           claims.UserID,
			Role:         claims.Role,
			DepartmentID: claims.DepartmentID,
			Email:        claims.Email,
			FullName:     claims.FullName,
		})
		c.Next()
	}
}

// RequireRole restricts an endpoint to one or more authorized roles (RBAC).
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		user, ok := GetAuthUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "Silakan masuk terlebih dahulu.",
				},
			})
			return
		}
		if _, match := allowed[user.Role]; !match {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": "Anda tidak memiliki izin untuk mengakses sumber daya ini.",
				},
			})
			return
		}
		c.Next()
	}
}

// GetAuthUser extracts AuthUser from the Gin context.
func GetAuthUser(c *gin.Context) (AuthUser, bool) {
	v, ok := c.Get(AuthUserKey)
	if !ok {
		return AuthUser{}, false
	}
	u, ok := v.(AuthUser)
	return u, ok
}
