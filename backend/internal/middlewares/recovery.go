package middlewares

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// Recovery catches panics, logs stack traces internally only, and hides them from clients (Security #19).
func Recovery(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				reqID, _ := c.Get(RequestIDKey)
				log.Error().
					Interface("request_id", reqID).
					Interface("panic", r).
					Str("stack", string(debug.Stack())).
					Msg("unhandled server panic")

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": gin.H{
						"code":       "INTERNAL_ERROR",
						"message":    "Terjadi kesalahan pada sistem, silakan coba lagi nanti.",
						"request_id": reqID,
					},
				})
			}
		}()
		c.Next()
	}
}
