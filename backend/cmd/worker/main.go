package main

import (
	"github.com/clustercare/backend/internal/config"
	"github.com/clustercare/backend/internal/jobs"
	"github.com/clustercare/backend/internal/logger"
	"github.com/hibiken/asynq"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("konfigurasi worker gagal dimuat: " + err.Error())
	}

	log := logger.New(cfg.LogLevel, cfg.IsProduction())

	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"default": 10,
			},
		},
	)

	emailHandler := jobs.NewEmailHandler(jobs.SMTPConfig{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		User:     cfg.SMTPUser,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
	}, log)

	mux := asynq.NewServeMux()
	mux.HandleFunc(jobs.TypeTicketNotification, emailHandler.HandleTicketNotification)
	mux.HandleFunc(jobs.TypePasswordResetEmail, emailHandler.HandlePasswordResetEmail)

	log.Info().Msg("ClusterCare background worker berjalan")
	if err := srv.Run(mux); err != nil {
		log.Fatal().Err(err).Msg("background worker berhenti karena galat")
	}
}
