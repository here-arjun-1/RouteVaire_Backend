package worker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"RouteVaire/internal/metrics"
	"RouteVaire/internal/queue"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

const (
	workerCount          = 5
	retryPollInterval    = 5 * time.Second
	retryBatchSize       = 50
	maxResponseBodyBytes = 1024
)

type DeliveryWorker struct {
	deliveries   *repository.DeliveryRepository
	rabbit       *queue.RabbitMQ
	client       *http.Client
	maxAttempts  int
	baseInterval time.Duration
	maxInterval  time.Duration
}

func NewDeliveryWorker(deliveries *repository.DeliveryRepository, rabbit *queue.RabbitMQ, maxAttempts int, baseInterval, maxInterval time.Duration) *DeliveryWorker {
	return &DeliveryWorker{
		deliveries:   deliveries,
		rabbit:       rabbit,
		client:       newHTTPClient(),
		maxAttempts:  maxAttempts,
		baseInterval: baseInterval,
		maxInterval:  maxInterval,
	}
}

func (w *DeliveryWorker) Start(ctx context.Context) error {
	jobs, err := w.rabbit.ConsumeDeliveries(workerCount)
	if err != nil {
		return err
	}

	for range workerCount {
		go func() {
			for job := range jobs {
				id, err := strconv.ParseUint(string(job.Body), 10, strconv.IntSize)
				if err != nil {
					log.Println("invalid delivery job: ", err)
					_ = job.Nack(false, false)
					continue
				}
				jobCtx, span := otel.Tracer("worker").Start(queue.ExtractTrace(ctx, job.Headers), "process delivery")
				deadLettered, err := w.process(jobCtx, uint(id))
				span.End()
				if err != nil {
					log.Println("delivery job failed: ", err)
					time.Sleep(time.Second)
					_ = job.Nack(false, true)
					continue
				}
				if deadLettered {
					_ = job.Nack(false, false)
					continue
				}
				_ = job.Ack(false)
			}
			log.Fatal("rabbitmq connection closed")
		}()
	}

	ids, err := w.deliveries.ListPendingIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := w.rabbit.PublishDelivery(ctx, id); err != nil {
			return err
		}
	}

	go w.runRetryScheduler(ctx)
	return nil
}

func (w *DeliveryWorker) runRetryScheduler(ctx context.Context) {
	ticker := time.NewTicker(retryPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.dispatchDueRetries(ctx)
		}
	}
}

func (w *DeliveryWorker) dispatchDueRetries(ctx context.Context) {
	ids, err := w.deliveries.ClaimDueRetries(ctx, retryBatchSize)
	if err != nil {
		log.Println("claim due retries failed: ", err)
		return
	}
	for _, id := range ids {
		if err := w.rabbit.PublishDelivery(ctx, id); err != nil {
			log.Println("publish retry delivery failed: ", err)
			_ = w.deliveries.RequeueRetry(ctx, id, time.Now())
		}
	}
}

func (w *DeliveryWorker) process(ctx context.Context, id uint) (bool, error) {
	job, err := w.deliveries.FindPendingJob(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	nextAttempt := job.Attempts + 1
	if !job.EndpointExists {
		return w.moveToDLQ(ctx, id, job, repository.AttemptInput{
			AttemptNumber: nextAttempt,
			Status:        "failed",
			ErrorMessage:  "endpoint not found",
			AttemptedAt:   time.Now(),
		})
	}
	if !job.IsActive {
		return w.moveToDLQ(ctx, id, job, repository.AttemptInput{
			AttemptNumber: nextAttempt,
			Status:        "failed",
			ErrorMessage:  "endpoint is disabled",
			AttemptedAt:   time.Now(),
		})
	}

	code, body, durationMs, err := w.send(ctx, job)
	metrics.WebhookDeliveryDuration.Observe(float64(durationMs) / 1000)
	if err == nil {
		metrics.WebhookDeliveriesTotal.WithLabelValues("success").Inc()
	} else {
		metrics.WebhookDeliveriesTotal.WithLabelValues("failed").Inc()
	}
	attempt := repository.AttemptInput{
		AttemptNumber: nextAttempt,
		Status:        "success",
		ResponseCode:  code,
		ResponseBody:  body,
		DurationMs:    durationMs,
		AttemptedAt:   time.Now(),
	}
	if err == nil {
		return false, w.deliveries.RecordSuccess(ctx, id, attempt)
	}

	attempt.Status = "failed"
	attempt.ErrorMessage = err.Error()

	maxAttempts := job.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = w.maxAttempts
	}
	if job.RetryEnabled && nextAttempt < maxAttempts {
		return false, w.deliveries.ScheduleRetry(ctx, id, NextRetryTime(nextAttempt, w.baseInterval, w.maxInterval), attempt)
	}
	return w.moveToDLQ(ctx, id, job, attempt)
}

func (w *DeliveryWorker) moveToDLQ(ctx context.Context, id uint, job *repository.DeliveryJob, attempt repository.AttemptInput) (bool, error) {
	dlqID, err := security.GenerateDLQID()
	if err != nil {
		return false, err
	}
	if err := w.deliveries.MoveToDLQ(ctx, id, attempt, dlqID, job.ApplicationID, job.EventRowID, job.EndpointID); err != nil {
		return false, err
	}
	metrics.WebhookDeliveriesTotal.WithLabelValues("dlq").Inc()
	return true, nil
}

func (w *DeliveryWorker) send(ctx context.Context, job *repository.DeliveryJob) (int, string, int64, error) {
	ctx, span := otel.Tracer("worker").Start(ctx, "send webhook")
	defer span.End()
	span.SetAttributes(
		attribute.String("event.id", job.EventID),
		attribute.String("event.type", job.EventType),
		attribute.Int("attempt", job.Attempts+1),
	)

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, job.URL, bytes.NewReader(job.Payload))
	if err != nil {
		return 0, "", 0, errors.New("invalid endpoint url")
	}

	timestamp := strconv.FormatInt(start.Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-RouteVaire-Event-Id", job.EventID)
	req.Header.Set("X-RouteVaire-Event-Type", job.EventType)
	req.Header.Set("X-RouteVaire-Timestamp", timestamp)
	req.Header.Set("X-RouteVaire-Signature", security.SignWebhook(job.Secret, timestamp, job.Payload))

	res, err := w.client.Do(req)
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		span.SetStatus(codes.Error, err.Error())
		return 0, "", durationMs, err
	}
	defer func() {
		_ = res.Body.Close()
	}()

	span.SetAttributes(attribute.Int("http.response.status_code", res.StatusCode))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		span.SetStatus(codes.Error, "endpoint returned an error status")
		bodyBytes, _ := io.ReadAll(io.LimitReader(res.Body, maxResponseBodyBytes))
		return res.StatusCode, strings.TrimSpace(string(bodyBytes)), durationMs, fmt.Errorf("endpoint returned status %d", res.StatusCode)
	}
	return res.StatusCode, "", durationMs, nil
}
