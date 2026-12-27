package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// LocalStorage provides a local-development ObjectStorage fallback when S3/R2/MinIO is not configured.
// Files are stored outside public/executable directories and served ONLY via expiring HMAC-signed URLs.
// Production deployments MUST use S3/R2 (Security #20).
type LocalStorage struct {
	baseDir      string
	signingKey   []byte
	publicAPIURL string
}

func NewLocalStorage(baseDir, signingSecret, publicAPIURL string) (*LocalStorage, error) {
	if baseDir == "" {
		baseDir = "./storage_data"
	}
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, fmt.Errorf("gagal membuat direktori storage lokal: %w", err)
	}
	return &LocalStorage{
		baseDir:      abs,
		signingKey:   []byte(signingSecret),
		publicAPIURL: strings.TrimRight(publicAPIURL, "/"),
	}, nil
}

func (l *LocalStorage) safePath(key string) (string, error) {
	clean := filepath.Clean(strings.TrimPrefix(key, "/"))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", errors.New("path file tidak valid")
	}
	full := filepath.Join(l.baseDir, clean)
	if !strings.HasPrefix(full, l.baseDir+string(os.PathSeparator)) {
		return "", errors.New("akses path di luar direktori storage ditolak")
	}
	return full, nil
}

func (l *LocalStorage) sign(key string, exp int64) string {
	mac := hmac.New(sha256.New, l.signingKey)
	_, _ = fmt.Fprintf(mac, "%s:%d", key, exp)
	return hex.EncodeToString(mac.Sum(nil))
}

func (l *LocalStorage) Upload(_ context.Context, key string, data []byte, _ string) error {
	full, err := l.safePath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o600)
}

func (l *LocalStorage) PresignedURL(_ context.Context, key string, expiry time.Duration) (string, error) {
	if expiry <= 0 {
		expiry = 10 * time.Minute
	}
	cleanKey := strings.TrimPrefix(filepath.ToSlash(key), "/")
	exp := time.Now().UTC().Add(expiry).Unix()
	sig := l.sign(cleanKey, exp)
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", sig)
	return fmt.Sprintf("%s/api/v1/local-files/%s?%s", l.publicAPIURL, cleanKey, q.Encode()), nil
}

func (l *LocalStorage) VerifyAndRead(key, expStr, sig string) ([]byte, string, error) {
	cleanKey := strings.TrimPrefix(filepath.ToSlash(key), "/")
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().UTC().Unix() > exp {
		return nil, "", errors.New("tautan file telah kedaluwarsa")
	}
	expected := l.sign(cleanKey, exp)
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return nil, "", errors.New("tanda tangan tautan file tidak valid")
	}
	full, err := l.safePath(cleanKey)
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, "", err
	}
	mime := http.DetectContentType(data)
	return data, mime, nil
}
