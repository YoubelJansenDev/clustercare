package handlers

import (
	"errors"
	"net/http"

	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func writeData(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func writeList(c *gin.Context, data any, meta any) {
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

func writeError(c *gin.Context, log zerolog.Logger, err error) {
	var appErr *services.AppError
	if errors.As(err, &appErr) {
		status := http.StatusBadRequest
		switch {
		case errors.Is(appErr.Kind, services.ErrUnauthorized):
			status = http.StatusUnauthorized
		case errors.Is(appErr.Kind, services.ErrForbidden):
			status = http.StatusForbidden
		case errors.Is(appErr.Kind, services.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(appErr.Kind, services.ErrConflict), errors.Is(appErr.Kind, services.ErrInvalidState):
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{
			"error": gin.H{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
		return
	}

	reqID, _ := c.Get(middlewares.RequestIDKey)
	log.Error().Err(err).Interface("request_id", reqID).Msg("internal handler error")
	c.JSON(http.StatusInternalServerError, gin.H{
		"error": gin.H{
			"code":       "INTERNAL_ERROR",
			"message":    "Terjadi kesalahan pada sistem, silakan coba lagi nanti.",
			"request_id": reqID,
		},
	})
}

func writeValidationError(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": gin.H{
			"code":    "VALIDATION_ERROR",
			"message": message,
		},
	})
}
