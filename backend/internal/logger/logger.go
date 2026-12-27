package logger

import (
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"password_hash": {},
	"token":         {},
	"jwt":           {},
	"authorization": {},
	"cookie":        {},
	"set-cookie":    {},
	"csrf_token":    {},
	"x-csrf-token":  {},
	"api_key":       {},
	"secret":        {},
	"s3_secret_key": {},
	"smtp_password": {},
}

// New initializes a structured zerolog.Logger with safe defaults.
func New(level string, isProd bool) zerolog.Logger {
	lvl, err := zerolog.ParseLevel(strings.ToLower(strings.TrimSpace(level)))
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)
	zerolog.TimeFieldFormat = time.RFC3339

	out := os.Stdout
	l := zerolog.New(out).With().Timestamp().Str("service", "clustercare-api").Logger()
	if !isProd {
		l = l.Output(zerolog.ConsoleWriter{Out: out, TimeFormat: "15:04:05"})
	}
	return l
}

// RedactMap returns a shallow copy of fields with sensitive values masked (Security #12).
func RedactMap(fields map[string]any) map[string]any {
	out := make(map[string]any, len(fields))
	for k, v := range fields {
		if _, isSensitive := sensitiveKeys[strings.ToLower(k)]; isSensitive {
			out[k] = "[REDACTED]"
		} else {
			out[k] = v
		}
	}
	return out
}
