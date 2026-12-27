package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/repositories"
	"github.com/clustercare/backend/internal/security"
	"github.com/google/uuid"
)

type UserRepo interface {
	CreateResidentWithUnit(ctx context.Context, user *models.User, clusterID uuid.UUID, block, houseNumber string) (*models.Unit, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByIDWithUnit(ctx context.Context, id uuid.UUID) (*models.User, error)
	SaveResetToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	ConsumeResetTokenAndUpdatePassword(ctx context.Context, tokenHash, newPasswordHash string) error
}

type ClusterChecker interface {
	ClusterExists(ctx context.Context, id uuid.UUID) (bool, error)
}

type AuthService struct {
	users       UserRepo
	clusters    ClusterChecker
	notifier    jobs.Notifier
	jwtSecret   string
	frontendURL string
}

func NewAuthService(users UserRepo, clusters ClusterChecker, notifier jobs.Notifier, jwtSecret, frontendURL string) *AuthService {
	return &AuthService{
		users:       users,
		clusters:    clusters,
		notifier:    notifier,
		jwtSecret:   jwtSecret,
		frontendURL: strings.TrimRight(frontendURL, "/"),
	}
}

func (s *AuthService) RegisterResident(ctx context.Context, req models.RegisterRequest) (*models.User, string, error) {
	exists, err := s.clusters.ClusterExists(ctx, req.ClusterID)
	if err != nil {
		return nil, "", err
	}
	if !exists {
		return nil, "", NewAppError(ErrValidation, "INVALID_CLUSTER", "Cluster yang dipilih tidak ditemukan.")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := s.users.FindByEmail(ctx, email); err == nil {
		return nil, "", NewAppError(ErrConflict, "EMAIL_EXISTS", "Email sudah terdaftar. Silakan gunakan email lain atau masuk.")
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, "", NewAppError(ErrValidation, "WEAK_PASSWORD", err.Error())
	}

	user := &models.User{
		FullName:     strings.TrimSpace(req.FullName),
		Email:        email,
		Phone:        strings.TrimSpace(req.Phone),
		PasswordHash: hash,
		Role:         models.RoleResident,
		IsActive:     true,
	}

	unit, err := s.users.CreateResidentWithUnit(ctx, user, req.ClusterID, strings.ToUpper(strings.TrimSpace(req.Block)), strings.ToUpper(strings.TrimSpace(req.HouseNumber)))
	if err != nil {
		return nil, "", NewAppError(ErrConflict, "UNIT_UNAVAILABLE", err.Error())
	}
	user.Unit = unit

	token, err := security.GenerateSessionToken(s.jwtSecret, user.ID, user.Role, user.DepartmentID, user.Email, user.FullName, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (*models.User, string, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, "", NewAppError(ErrUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi salah.")
	}
	if !user.IsActive {
		return nil, "", NewAppError(ErrForbidden, "ACCOUNT_DISABLED", "Akun Anda sedang dinonaktifkan. Hubungi pengelola cluster.")
	}

	ok, err := security.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		return nil, "", NewAppError(ErrUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi salah.")
	}

	fullUser, err := s.users.FindByIDWithUnit(ctx, user.ID)
	if err == nil {
		user = fullUser
	}

	token, err := security.GenerateSessionToken(s.jwtSecret, user.ID, user.Role, user.DepartmentID, user.Email, user.FullName, 24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := s.users.FindByIDWithUnit(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, NewAppError(ErrNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.")
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, req models.ForgotPasswordRequest) error {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		// Return success silently to prevent user enumeration
		return nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	plainToken := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plainToken))
	tokenHash := hex.EncodeToString(sum[:])

	if err := s.users.SaveResetToken(ctx, user.ID, tokenHash, time.Now().UTC().Add(30*time.Minute)); err != nil {
		return err
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, plainToken)
	_ = s.notifier.EnqueuePasswordResetEmail(ctx, jobs.PasswordResetPayload{
		ToEmail:  user.Email,
		ResetURL: resetURL,
	})
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, req models.ResetPasswordRequest) error {
	hash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return NewAppError(ErrValidation, "WEAK_PASSWORD", err.Error())
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(req.Token)))
	tokenHash := hex.EncodeToString(sum[:])
	if err := s.users.ConsumeResetTokenAndUpdatePassword(ctx, tokenHash, hash); err != nil {
		return NewAppError(ErrValidation, "INVALID_RESET_TOKEN", err.Error())
	}
	return nil
}
