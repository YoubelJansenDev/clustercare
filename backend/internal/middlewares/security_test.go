package middlewares

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func TestCSRFMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFMiddleware())
	r.POST("/mutate", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	// Missing cookie and header -> 403
	req := httptest.NewRequest(http.MethodPost, "/mutate", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", w.Code)
	}

	// Matching cookie and header -> 200
	req2 := httptest.NewRequest(http.MethodPost, "/mutate", nil)
	req2.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "abc123token"})
	req2.Header.Set(CSRFHeaderName, "abc123token")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 with matching CSRF token, got %d", w2.Code)
	}
}

func TestRateLimiter_BlocksSixthAttempt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(nil)
	r := gin.New()
	r.POST("/login", rl.Limit("auth", 5, time.Minute), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 1; i <= 5; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i, w.Code)
		}
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("attempt 6: expected 429, got %d", w.Code)
	}
}

func TestCORS_AllowlistOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS([]string{"https://clustercare.example.com"}))
	r.GET("/data", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	// Disallowed origin preflight -> 403
	reqBad := httptest.NewRequest(http.MethodOptions, "/data", nil)
	reqBad.Header.Set("Origin", "https://evil.example.com")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed origin, got %d", wBad.Code)
	}

	// Allowed origin -> echoed header
	reqOK := httptest.NewRequest(http.MethodGet, "/data", nil)
	reqOK.Header.Set("Origin", "https://clustercare.example.com")
	wOK := httptest.NewRecorder()
	r.ServeHTTP(wOK, reqOK)
	if got := wOK.Header().Get("Access-Control-Allow-Origin"); got != "https://clustercare.example.com" {
		t.Fatalf("expected allowed origin header, got %q", got)
	}
}

func TestSecurityHeadersAndRecoveryHidesStackTrace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	silentLog := zerolog.New(io.Discard)
	r := gin.New()
	r.Use(RequestID())
	r.Use(SecurityHeaders(true))
	r.Use(Recovery(silentLog))
	r.GET("/boom", func(c *gin.Context) { panic("secret database credential leaked!") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret database") || strings.Contains(w.Body.String(), "goroutine") {
		t.Fatalf("stack trace or secret leaked in response: %s", w.Body.String())
	}
	if w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing required HTTP security headers")
	}
	if w.Header().Get("Strict-Transport-Security") == "" {
		t.Fatalf("missing HSTS header")
	}
}
