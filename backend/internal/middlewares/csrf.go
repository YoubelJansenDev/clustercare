package middlewares

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CSRFCookieName = "clustercare_csrf"
	CSRFHeaderName = "X-CSRF-Token"
)

// IssueCSRFToken sets a random double-submit CSRF cookie and returns the token in JSON (Security #24).
func IssueCSRFToken(secure bool, domain string) gin.HandlerFunc {
	return func(c *gin.Context) {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    "CSRF_GEN_ERROR",
					"message": "Gagal menyiapkan token keamanan.",
				},
			})
			return
		}
		token := hex.EncodeToString(buf)
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(CSRFCookieName, token, 86400, "/", domain, secure, false)
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{"csrf_token": token},
		})
	}
}

// CSRFMiddleware enforces matching double-submit CSRF cookie and X-CSRF-Token header on mutating methods (Security #24).
func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		cookieToken, err := c.Cookie(CSRFCookieName)
		headerToken := c.GetHeader(CSRFHeaderName)
		if err != nil || cookieToken == "" || headerToken == "" ||
			len(cookieToken) != len(headerToken) ||
			subtle.ConstantTimeCompare([]byte(cookieToken), []byte(headerToken)) != 1 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "CSRF_INVALID",
					"message": "Token keamanan (CSRF) tidak valid atau kedaluwarsa. Muat ulang halaman lalu coba lagi.",
				},
			})
			return
		}
		c.Next()
	}
}
