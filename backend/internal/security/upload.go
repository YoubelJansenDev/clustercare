package security

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"time"

	"github.com/google/uuid"
)

const (
	MaxPhotoSizeBytes          int64 = 5 * 1024 * 1024  // 5 MB
	MaxRenovationPlanSizeBytes int64 = 10 * 1024 * 1024 // 10 MB
	MaxAttachmentsPerTicket          = 5
)

var (
	ErrEmptyFile        = errors.New("file tidak boleh kosong")
	ErrFileTooLarge     = errors.New("ukuran file melebihi batas maksimal")
	ErrUnsupportedMedia = errors.New("format file tidak didukung (hanya JPEG, PNG, WebP yang diizinkan)")
)

var (
	jpegMagic = []byte{0xFF, 0xD8, 0xFF}
	pngMagic  = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	pdfMagic  = []byte("%PDF-")
)

// ValidateUpload inspects exact binary magic bytes (never trusting client extension or MIME header) (Security #20).
func ValidateUpload(data []byte, maxBytes int64, allowPDF bool) (mimeType string, ext string, err error) {
	if len(data) == 0 {
		return "", "", ErrEmptyFile
	}
	if int64(len(data)) > maxBytes {
		return "", "", fmt.Errorf("%w (maks %d MB)", ErrFileTooLarge, maxBytes/(1024*1024))
	}

	switch {
	case len(data) >= len(jpegMagic) && bytes.HasPrefix(data, jpegMagic):
		return "image/jpeg", ".jpg", nil
	case len(data) >= len(pngMagic) && bytes.HasPrefix(data, pngMagic):
		return "image/png", ".png", nil
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "image/webp", ".webp", nil
	case allowPDF && len(data) >= len(pdfMagic) && bytes.HasPrefix(data, pdfMagic):
		return "application/pdf", ".pdf", nil
	default:
		if allowPDF {
			return "", "", errors.New("format file tidak didukung (hanya JPEG, PNG, WebP, atau PDF yang diizinkan)")
		}
		return "", "", ErrUnsupportedMedia
	}
}

// GenerateStorageKey builds a randomized UUID v4 storage key isolated from original filenames (Security #20).
func GenerateStorageKey(prefix, ext string) string {
	now := time.Now().UTC()
	return path.Join(prefix, now.Format("2006"), now.Format("01"), uuid.NewString()+ext)
}
