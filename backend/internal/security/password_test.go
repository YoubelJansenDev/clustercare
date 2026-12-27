package security

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword_Argon2id(t *testing.T) {
	hash, err := HashPassword("SandiKuat#2026")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("expected Argon2id PHC hash, got %q", hash)
	}

	ok, err := VerifyPassword("SandiKuat#2026", hash)
	if err != nil || !ok {
		t.Fatalf("expected password verification to succeed, ok=%v err=%v", ok, err)
	}

	ok, err = VerifyPassword("SandiSalah#1234", hash)
	if err != nil {
		t.Fatalf("unexpected error on wrong password: %v", err)
	}
	if ok {
		t.Fatalf("expected wrong password to fail verification")
	}
}

func TestHashPassword_RejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("1234567"); err == nil {
		t.Fatalf("expected short password (<8 chars) to be rejected")
	}
}

func TestVerifyPassword_RejectsInvalidFormat(t *testing.T) {
	if _, err := VerifyPassword("whatever", "md5:d41d8cd98f00b204e9800998ecf8427e"); err == nil {
		t.Fatalf("expected non-Argon2id hash to be rejected")
	}
}
