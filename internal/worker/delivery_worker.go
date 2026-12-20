package worker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"RouteVaire/internal/queue"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"

	"gorm.io/gorm"
)

const workerCount = 5

type DeliveryWorker struct {
	deliveries *repository.DeliveryRepository
	rabbit     *queue.RabbitMQ
	client     *http.Client
}

func NewDeliveryWorker(deliveries *repository.DeliveryRepository, rabbit *queue.RabbitMQ) *DeliveryWorker {
	return &DeliveryWorker{
		deliveries: deliveries,
		rabbit:     rabbit,
		client:     newHTTPClient(),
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
				if err := w.process(ctx, uint(id)); err != nil {
					log.Println("delivery job failed: ", err)
					time.Sleep(time.Second)
					_ = job.Nack(false, true)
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
	return nil
}

func (w *DeliveryWorker) process(ctx context.Context, id uint) error {
	job, err := w.deliveries.FindPendingJob(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return w.deliveries.MarkFailed(ctx, id, 0, "endpoint not found")
	}
	if err != nil {
		return err
	}
	if !job.IsActive {
		return w.deliveries.MarkFailed(ctx, id, 0, "endpoint is disabled")
	}

	code, err := w.send(ctx, job)
	if err != nil {
		return w.deliveries.MarkFailed(ctx, id, code, err.Error())
	}
	return w.deliveries.MarkDelivered(ctx, id, code)
}

func (w *DeliveryWorker) send(ctx context.Context, job *repository.DeliveryJob) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, job.URL, bytes.NewReader(job.Payload))
	if err != nil {
		return 0, errors.New("invalid endpoint url")
	}

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-RouteVaire-Event-Id", job.EventID)
	req.Header.Set("X-RouteVaire-Event-Type", job.EventType)
	req.Header.Set("X-RouteVaire-Timestamp", timestamp)
	req.Header.Set("X-RouteVaire-Signature", security.SignWebhook(job.Secret, timestamp, job.Payload))

	res, err := w.client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return 0, err
	}
	defer func() {
		_ = res.Body.Close()
	}()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return res.StatusCode, fmt.Errorf("endpoint returned status %d", res.StatusCode)
	}
	return res.StatusCode, nil
}
