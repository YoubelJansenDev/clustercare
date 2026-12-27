package handlers

import (
	"net/http"

	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/security"
	"github.com/clustercare/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type AuthHandler struct {
	auth         *services.AuthService
	log          zerolog.Logger
	cookieSecure bool
	cookieDomain string
}

func NewAuthHandler(auth *services.AuthService, log zerolog.Logger, cookieSecure bool, cookieDomain string) *AuthHandler {
	return &AuthHandler{auth: auth, log: log, cookieSecure: cookieSecure, cookieDomain: cookieDomain}
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(security.SessionCookieName, token, 86400, "/", h.cookieDomain, h.cookieSecure, true)
}

func (h *AuthHandler) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(security.SessionCookieName, "", -1, "/", h.cookieDomain, h.cookieSecure, true)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Data pendaftaran tidak valid. Periksa kembali nama, email, telepon, kata sandi (min. 8 karakter), dan data unit rumah Anda.")
		return
	}
	user, token, err := h.auth.RegisterResident(c.Request.Context(), req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	h.setSessionCookie(c, token)
	writeData(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Email dan kata sandi wajib diisi dengan format yang benar.")
		return
	}
	user, token, err := h.auth.Login(c.Request.Context(), req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	h.setSessionCookie(c, token)
	writeData(c, http.StatusOK, user)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	h.clearSessionCookie(c)
	writeData(c, http.StatusOK, gin.H{"message": "Berhasil keluar dari akun."})
}

func (h *AuthHandler) Me(c *gin.Context) {
	authUser, ok := middlewares.GetAuthUser(c)
	if !ok {
		writeError(c, h.log, services.NewAppError(services.ErrUnauthorized, "UNAUTHORIZED", "Silakan masuk terlebih dahulu."))
		return
	}
	user, err := h.auth.GetMe(c.Request.Context(), authUser.ID)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, user)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req models.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Masukkan alamat email yang valid.")
		return
	}
	if err := h.auth.ForgotPassword(c.Request.Context(), req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{
		"message": "Jika email terdaftar, tautan reset kata sandi telah dikirim ke email Anda.",
	})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Token reset tidak valid atau kata sandi baru kurang dari 8 karakter.")
		return
	}
	if err := h.auth.ResetPassword(c.Request.Context(), req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Kata sandi berhasil diperbarui. Silakan masuk kembali."})
}
