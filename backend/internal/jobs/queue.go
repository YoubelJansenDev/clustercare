package jobs

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

const (
	TypeTicketNotification = "email:ticket_notification"
	TypePasswordResetEmail = "email:password_reset"
)

type TicketNotificationPayload struct {
	ToEmail    string `json:"to_email"`
	TicketCode string `json:"ticket_code"`
	Status     string `json:"status"`
	Subject    string `json:"subject"`
	Message    string `json:"message"`
}

type PasswordResetPayload struct {
	ToEmail  string `json:"to_email"`
	ResetURL string `json:"reset_url"`
}

// Notifier dispatches slow email notifications to a background queue (Security #16).
type Notifier interface {
	EnqueueTicketNotification(ctx context.Context, p TicketNotificationPayload) error
	EnqueuePasswordResetEmail(ctx context.Context, p PasswordResetPayload) error
}

// AsynqNotifier enqueues jobs into Redis using Asynq.
type AsynqNotifier struct {
	client *asynq.Client
	log    zerolog.Logger
}

func NewAsynqNotifier(client *asynq.Client, log zerolog.Logger) *AsynqNotifier {
	return &AsynqNotifier{client: client, log: log}
}

func (n *AsynqNotifier) EnqueueTicketNotification(_ context.Context, p TicketNotificationPayload) error {
	if n.client == nil || p.ToEmail == "" {
		return nil
	}
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	task := asynq.NewTask(TypeTicketNotification, body, asynq.MaxRetry(3), asynq.Timeout(15*time.Second))
	if _, err := n.client.Enqueue(task); err != nil {
		n.log.Warn().Err(err).Str("ticket_code", p.TicketCode).Msg("gagal memasukkan notifikasi tiket ke antrean")
		return err
	}
	return nil
}

func (n *AsynqNotifier) EnqueuePasswordResetEmail(_ context.Context, p PasswordResetPayload) error {
	if n.client == nil || p.ToEmail == "" {
		return nil
	}
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	task := asynq.NewTask(TypePasswordResetEmail, body, asynq.MaxRetry(3), asynq.Timeout(15*time.Second))
	if _, err := n.client.Enqueue(task); err != nil {
		n.log.Warn().Err(err).Msg("gagal memasukkan email reset sandi ke antrean")
		return err
	}
	return nil
}

// NoopNotifier is used when Redis is unavailable or during unit tests.
type NoopNotifier struct{}

func (NoopNotifier) EnqueueTicketNotification(context.Context, TicketNotificationPayload) error {
	return nil
}
func (NoopNotifier) EnqueuePasswordResetEmail(context.Context, PasswordResetPayload) error {
	return nil
}
