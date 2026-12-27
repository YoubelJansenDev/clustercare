package services

import "errors"

var (
	ErrUnauthorized   = errors.New("email atau kata sandi salah")
	ErrForbidden      = errors.New("anda tidak memiliki izin untuk mengakses data ini")
	ErrNotFound       = errors.New("data tidak ditemukan")
	ErrConflict       = errors.New("konflik data")
	ErrInvalidState   = errors.New("perubahan status tiket tidak valid untuk kondisi saat ini")
	ErrValidation     = errors.New("data tidak valid")
)

// AppError wraps a client-safe Indonesian error message with a stable code.
type AppError struct {
	Kind    error
	Code    string
	Message string
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Kind }

func NewAppError(kind error, code, msg string) *AppError {
	return &AppError{Kind: kind, Code: code, Message: msg}
}
