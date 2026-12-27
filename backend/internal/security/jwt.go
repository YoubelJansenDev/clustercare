package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const SessionCookieName = "clustercare_session"

// Claims represents the authenticated user payload stored inside the signed session JWT.
type Claims struct {
	UserID       uuid.UUID  `json:"uid"`
	Role         string     `json:"role"`
	DepartmentID *uuid.UUID `json:"did,omitempty"`
	Email        string     `json:"email"`
	FullName     string     `json:"name"`
	jwt.RegisteredClaims
}

// GenerateSessionToken creates a signed HS256 JWT valid for 24 hours.
func GenerateSessionToken(secret string, userID uuid.UUID, role string, deptID *uuid.UUID, email, fullName string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	now := time.Now().UTC()
	claims := Claims{
		UserID:       userID,
		Role:         role,
		DepartmentID: deptID,
		Email:        email,
		FullName:     fullName,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "clustercare",
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        uuid.NewString(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseSessionToken verifies signature, algorithm, and expiration of a session JWT.
func ParseSessionToken(secret, tokenStr string) (*Claims, error) {
	if tokenStr == "" {
		return nil, errors.New("token kosong")
	}
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak diizinkan: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithIssuer("clustercare"))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("token sesi tidak valid")
	}
	return claims, nil
}
