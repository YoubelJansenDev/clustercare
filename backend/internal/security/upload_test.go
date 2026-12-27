package security

import (
	"strings"
	"testing"
)

func TestValidateUpload_MagicBytes(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		allowPDF bool
		wantMIME string
		wantExt  string
		wantErr  bool
	}{
		{"valid jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}, false, "image/jpeg", ".jpg", false},
		{"valid png", []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00}, false, "image/png", ".png", false},
		{"valid webp", []byte("RIFF\x24\x00\x00\x00WEBPVP8 "), false, "image/webp", ".webp", false},
		{"valid pdf allowed", []byte("%PDF-1.7\n1 0 obj"), true, "application/pdf", ".pdf", false},
		{"pdf rejected when disallowed", []byte("%PDF-1.7\n1 0 obj"), false, "", "", true},
		{"spoofed script disguised as jpg", []byte("<?php echo 'hack'; ?>"), true, "", "", true},
		{"empty file", []byte{}, true, "", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ext, err := ValidateUpload(tc.data, MaxPhotoSizeBytes, tc.allowPDF)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (mime=%s)", mime)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if mime != tc.wantMIME || ext != tc.wantExt {
				t.Fatalf("got (%s, %s), want (%s, %s)", mime, ext, tc.wantMIME, tc.wantExt)
			}
		})
	}
}

func TestValidateUpload_OversizeRejected(t *testing.T) {
	data := make([]byte, MaxPhotoSizeBytes+10)
	copy(data, []byte{0xFF, 0xD8, 0xFF, 0xE0})
	if _, _, err := ValidateUpload(data, MaxPhotoSizeBytes, false); err == nil {
		t.Fatalf("expected oversized file to be rejected")
	}
}

func TestGenerateStorageKey_UUID(t *testing.T) {
	k1 := GenerateStorageKey("tickets", ".webp")
	k2 := GenerateStorageKey("tickets", ".webp")
	if k1 == k2 {
		t.Fatalf("expected randomized unique keys, got identical %s", k1)
	}
	if !strings.HasSuffix(k1, ".webp") {
		t.Fatalf("expected .webp suffix, got %s", k1)
	}
}
