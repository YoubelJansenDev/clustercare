package storage

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const storageTimeout = 8 * time.Second

// ObjectStorage defines isolated binary storage operations (S3/R2/MinIO).
type ObjectStorage interface {
	Upload(ctx context.Context, key string, data []byte, contentType string) error
	PresignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}

// S3Storage implements ObjectStorage using minio-go (compatible with MinIO, R2, and AWS S3).
type S3Storage struct {
	client *minio.Client
	bucket string
}

// NewS3Storage initializes an S3-compatible client and ensures the bucket exists.
func NewS3Storage(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*S3Storage, error) {
	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return nil, fmt.Errorf("konfigurasi object storage belum lengkap")
	}
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuat klien object storage: %w", err)
	}

	s := &S3Storage{client: client, bucket: bucket}
	ctx, cancel := context.WithTimeout(context.Background(), storageTimeout)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err == nil && !exists {
		_ = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
	}
	return s, nil
}

// Upload stores validated file bytes under a randomized UUID key with a strict timeout (Security #11, #20).
func (s *S3Storage) Upload(ctx context.Context, key string, data []byte, contentType string) error {
	tctx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()

	reader := bytes.NewReader(data)
	_, err := s.client.PutObject(tctx, s.bucket, key, reader, int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("gagal mengunggah file ke storage: %w", err)
	}
	return nil
}

// PresignedURL generates a short-lived download URL for private objects after Anti-IDOR checks.
func (s *S3Storage) PresignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	if expiry <= 0 {
		expiry = 10 * time.Minute
	}
	tctx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()

	u, err := s.client.PresignedGetObject(tctx, s.bucket, key, expiry, url.Values{})
	if err != nil {
		return "", fmt.Errorf("gagal membuat tautan file sementara: %w", err)
	}
	return u.String(), nil
}
