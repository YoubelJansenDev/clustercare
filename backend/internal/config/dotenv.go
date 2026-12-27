package config

import (
	"bytes"
	"os"

	"github.com/joho/godotenv"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// LoadDotEnv reads .env files safely, stripping any leading UTF-8 BOM
// (common on Windows PowerShell 5.1) before passing content to godotenv.
// Existing process environment variables are never overwritten.
func LoadDotEnv(paths ...string) error {
	if len(paths) == 0 {
		paths = []string{".env"}
	}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		raw = bytes.TrimPrefix(raw, utf8BOM)
		envMap, err := godotenv.Unmarshal(string(raw))
		if err != nil {
			return err
		}
		for k, v := range envMap {
			if _, exists := os.LookupEnv(k); !exists {
				_ = os.Setenv(k, v)
			}
		}
	}
	return nil
}
