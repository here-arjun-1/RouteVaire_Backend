package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"RouteVaire/internal/mailer"

	"github.com/hibiken/asynq"
)

const TypeSendOTP = "email:send_otp"
const TypeSendInvite = "email:send_invite"

type SendOTPPayload struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type EmailClient struct {
	client *asynq.Client
}

func NewEmailClient(redisAddr, redisPassword string) *EmailClient {
	return &EmailClient{
		client: asynq.NewClient(asynq.RedisClientOpt{
			Addr:     redisAddr,
			Password: redisPassword,
		}),
	}
}

func (c *EmailClient) EnqueueSendOTP(ctx context.Context, email, otp string) error {
	payload, err := json.Marshal(SendOTPPayload{
		Email: email,
		OTP:   otp,
	})
	if err != nil {
		return err
	}

	task := asynq.NewTask(
		TypeSendOTP,
		payload,
		asynq.MaxRetry(5),
		asynq.Timeout(30*time.Second),
	)
	_, err = c.client.EnqueueContext(ctx, task)
	return err
}

func (c *EmailClient) Close() error {
	return c.client.Close()
}

type EmailWorker struct {
	server *asynq.Server
	mux    *asynq.ServeMux
	mailer *mailer.Mailer
}

func NewEmailWorker(redisAddr, redisPassword string, m *mailer.Mailer) *EmailWorker {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     redisAddr,
			Password: redisPassword,
		},
		asynq.Config{
			Concurrency: 5,
		},
	)

	w := &EmailWorker{
		server: srv,
		mux:    asynq.NewServeMux(),
		mailer: m,
	}
	w.mux.HandleFunc(TypeSendOTP, w.handleSendOTP)
	w.mux.HandleFunc(TypeSendInvite, w.handleSendInvite)
	return w
}

func (w *EmailWorker) Start() error {
	return w.server.Start(w.mux)
}

func (w *EmailWorker) Shutdown() {
	w.server.Shutdown()
}

func (w *EmailWorker) handleSendOTP(_ context.Context, t *asynq.Task) error {
	var payload SendOTPPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("%w: %w", asynq.SkipRetry, err)
	}
	return w.mailer.SendOTP(payload.Email, payload.OTP)
}

type SendInvitePayload struct {
	Email   string `json:"email"`
	OrgName string `json:"org_name"`
	Role    string `json:"role"`
	Code    string `json:"code"`
}

func (c *EmailClient) EnqueueSendInvite(ctx context.Context, email, orgName, role, code string) error {
	payload, err := json.Marshal(SendInvitePayload{
		Email:   email,
		OrgName: orgName,
		Role:    role,
		Code:    code,
	})
	if err != nil {
		return err
	}

	task := asynq.NewTask(
		TypeSendInvite,
		payload,
		asynq.MaxRetry(5),
		asynq.Timeout(30*time.Second),
	)
	_, err = c.client.EnqueueContext(ctx, task)
	return err
}

func (w *EmailWorker) handleSendInvite(_ context.Context, t *asynq.Task) error {
	var payload SendInvitePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("%w: %w", asynq.SkipRetry, err)
	}
	return w.mailer.SendInvite(payload.Email, payload.OrgName, payload.Role, payload.Code)
}
