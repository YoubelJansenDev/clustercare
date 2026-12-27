package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clustercare/backend/internal/config"
	"github.com/clustercare/backend/internal/handlers"
	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/logger"
	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/repositories"
	"github.com/clustercare/backend/internal/routes"
	"github.com/clustercare/backend/internal/services"
	"github.com/clustercare/backend/internal/storage"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("konfigurasi server gagal dimuat: " + err.Error())
	}

	log := logger.New(cfg.LogLevel, cfg.IsProduction())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal terhubung ke PostgreSQL")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("PostgreSQL tidak merespons ping")
	}

	var rdb *redis.Client
	var notifier jobs.Notifier = jobs.NoopNotifier{}
	var asynqClient *asynq.Client

	redisOpt := &redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}
	candidateRDB := redis.NewClient(redisOpt)
	if err := candidateRDB.Ping(ctx).Err(); err != nil {
		log.Warn().Err(err).Msg("Redis tidak tersedia; menggunakan rate limiter memori lokal & notifier noop")
		_ = candidateRDB.Close()
	} else {
		rdb = candidateRDB
		defer func() { _ = rdb.Close() }()
		asynqClient = asynq.NewClient(asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		defer func() { _ = asynqClient.Close() }()
		notifier = jobs.NewAsynqNotifier(asynqClient, log)
	}

	var objStorage storage.ObjectStorage
	var localStorage *storage.LocalStorage
	if cfg.S3Endpoint != "" && cfg.S3AccessKey != "" && cfg.S3SecretKey != "" {
		s3Store, err := storage.NewS3Storage(cfg.S3Endpoint, cfg.S3AccessKey, cfg.S3SecretKey, cfg.S3Bucket, cfg.S3UseSSL)
		if err != nil {
			log.Fatal().Err(err).Msg("gagal inisialisasi Object Storage (S3/R2/MinIO)")
		}
		objStorage = s3Store
	} else if !cfg.IsProduction() {
		ls, err := storage.NewLocalStorage(cfg.LocalStorageDir, cfg.JWTSecret, cfg.PublicAPIURL)
		if err != nil {
			log.Fatal().Err(err).Msg("gagal inisialisasi local storage pengembangan")
		}
		log.Warn().Str("dir", cfg.LocalStorageDir).Msg("S3 belum dikonfigurasi; menggunakan local storage sementara khusus mode development")
		objStorage = ls
		localStorage = ls
	} else {
		log.Fatal().Msg("S3_ENDPOINT, S3_ACCESS_KEY, dan S3_SECRET_KEY wajib diisi pada mode produksi (Security #20)")
	}

	userRepo := repositories.NewUserRepository(pool)
	masterRepo := repositories.NewMasterRepository(pool)
	ticketRepo := repositories.NewTicketRepository(pool)
	renoRepo := repositories.NewRenovationRepository(pool)

	authSvc := services.NewAuthService(userRepo, masterRepo, notifier, cfg.JWTSecret, cfg.FrontendURL)
	ticketSvc := services.NewTicketService(ticketRepo, userRepo, masterRepo, renoRepo, objStorage, notifier)
	renoSvc := services.NewRenovationService(renoRepo, ticketRepo, masterRepo, objStorage, notifier)

	router := routes.Setup(routes.Dependencies{
		Config:      cfg,
		Logger:      log,
		RateLimiter: middlewares.NewRateLimiter(rdb),
		Auth:        handlers.NewAuthHandler(authSvc, log, cfg.CookieSecure, cfg.CookieDomain),
		Master:      handlers.NewMasterHandler(masterRepo, renoSvc, log),
		Tickets:      handlers.NewTicketHandler(ticketSvc, log),
		Renovation:   handlers.NewRenovationHandler(renoSvc, log),
		LocalStorage: localStorage,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.Port).Str("env", cfg.AppEnv).Msg("ClusterCare API server berjalan")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server berhenti karena galat")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("mematikan server secara halus...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("gagal shutdown server")
	}
}
