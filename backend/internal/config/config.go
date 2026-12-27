package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds validated server configuration loaded from environment variables.
type Config struct {
	AppEnv           string
	Port             string
	LogLevel         string
	DatabaseURL      string
	JWTSecret        string
	CookieSecure     bool
	CookieDomain     string
	AllowedOrigins   []string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	S3Endpoint       string
	S3PublicEndpoint string
	S3AccessKey      string
	S3SecretKey      string
	S3Bucket         string
	S3UseSSL         bool
	LocalStorageDir  string
	PublicAPIURL     string
	SMTPHost         string
	SMTPPort         int
	SMTPUser         string
	SMTPPassword     string
	SMTPFrom         string
	FrontendURL      string
	SentryDSN        string
}

// IsProduction reports whether the application runs in production mode.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

// Load reads configuration from environment variables (and .env in non-production).
func Load() (*Config, error) {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = "development"
	}

	if !strings.EqualFold(appEnv, "production") {
		_ = godotenv.Load()
		if envFromDot := strings.TrimSpace(os.Getenv("APP_ENV")); envFromDot != "" {
			appEnv = envFromDot
		}
	}

	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	cookieSecure := parseBool(getEnv("COOKIE_SECURE", strconv.FormatBool(strings.EqualFold(appEnv, "production"))))
	s3UseSSL := parseBool(getEnv("S3_USE_SSL", "false"))

	rawOrigins := getEnv("ALLOWED_ORIGINS", "http://localhost:3000")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cfg := &Config{
		AppEnv:           appEnv,
		Port:             getEnv("PORT", "8080"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		DatabaseURL:      strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		CookieSecure:     cookieSecure,
		CookieDomain:     strings.TrimSpace(os.Getenv("COOKIE_DOMAIN")),
		AllowedOrigins:   origins,
		RedisAddr:        getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		RedisDB:          redisDB,
		S3Endpoint:       strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
		S3PublicEndpoint: getEnv("S3_PUBLIC_ENDPOINT", "http://localhost:9000"),
		S3AccessKey:      os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:      os.Getenv("S3_SECRET_KEY"),
		S3Bucket:         getEnv("S3_BUCKET", "clustercare-media"),
		S3UseSSL:         s3UseSSL,
		LocalStorageDir:  getEnv("LOCAL_STORAGE_DIR", "./storage_data"),
		PublicAPIURL:     getEnv("PUBLIC_API_URL", "http://localhost:"+getEnv("PORT", "8080")),
		SMTPHost:         strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:         smtpPort,
		SMTPUser:         strings.TrimSpace(os.Getenv("SMTP_USER")),
		SMTPPassword:     os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:         getEnv("SMTP_FROM", "noreply@clustercare.local"),
		FrontendURL:      getEnv("FRONTEND_URL", "http://localhost:3000"),
		SentryDSN:        strings.TrimSpace(os.Getenv("SENTRY_DSN")),
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL wajib diisi")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET wajib diisi minimal 32 karakter")
	}
	for _, o := range cfg.AllowedOrigins {
		if o == "*" && cfg.IsProduction() {
			return nil, fmt.Errorf("ALLOWED_ORIGINS tidak boleh wildcard '*' pada mode produksi (Security #10)")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseBool(v string) bool {
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	return err == nil && b
}
