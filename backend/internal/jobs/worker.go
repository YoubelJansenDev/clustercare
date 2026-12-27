package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

const smtpTimeout = 8 * time.Second

// SMTPConfig holds outbound email settings for the background worker.
type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

// EmailHandler processes queued email tasks with bounded external timeouts (Security #11, #16).
type EmailHandler struct {
	cfg SMTPConfig
	log zerolog.Logger
}

func NewEmailHandler(cfg SMTPConfig, log zerolog.Logger) *EmailHandler {
	return &EmailHandler{cfg: cfg, log: log}
}

func (h *EmailHandler) HandleTicketNotification(_ context.Context, t *asynq.Task) error {
	var p TicketNotificationPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("payload notifikasi tiket tidak valid: %w", err)
	}
	body := fmt.Sprintf("Halo Warga ClusterCare,\r\n\r\nPembaruan untuk tiket %s (Status: %s):\r\n%s\r\n\r\nSalam,\r\nPengelola ClusterCare",
		p.TicketCode, p.Status, p.Message)
	return h.sendEmail(p.ToEmail, p.Subject, body)
}

func (h *EmailHandler) HandlePasswordResetEmail(_ context.Context, t *asynq.Task) error {
	var p PasswordResetPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("payload reset sandi tidak valid: %w", err)
	}
	body := fmt.Sprintf("Halo,\r\n\r\nKami menerima permintaan reset kata sandi akun ClusterCare Anda.\r\nBuka tautan berikut (berlaku 30 menit):\r\n%s\r\n\r\nJika bukan Anda, abaikan email ini.", p.ResetURL)
	return h.sendEmail(p.ToEmail, "Reset Kata Sandi ClusterCare", body)
}

func (h *EmailHandler) sendEmail(to, subject, body string) error {
	if h.cfg.Host == "" {
		h.log.Info().Str("subject", subject).Msg("SMTP belum dikonfigurasi; email disimulasikan di worker")
		return nil
	}
	addr := net.JoinHostPort(h.cfg.Host, strconv.Itoa(h.cfg.Port))
	conn, err := net.DialTimeout("tcp", addr, smtpTimeout)
	if err != nil {
		return fmt.Errorf("gagal terhubung ke SMTP: %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(smtpTimeout))

	client, err := smtp.NewClient(conn, h.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if h.cfg.User != "" && h.cfg.Password != "" {
		auth := smtp.PlainAuth("", h.cfg.User, h.cfg.Password, h.cfg.Host)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(h.cfg.From); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	safeSubject := strings.ReplaceAll(strings.ReplaceAll(subject, "\r", ""), "\n", "")
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		h.cfg.From, to, safeSubject, body)
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
