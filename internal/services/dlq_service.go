package services

import (
	"context"
	"errors"
	"strings"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type DLQService struct {
	apps       *repository.AppRepository
	dlq        *repository.DLQRepository
	deliveries *repository.DeliveryRepository
	publisher  DeliveryPublisher
}

func NewDLQService(apps *repository.AppRepository, dlq *repository.DLQRepository, deliveries *repository.DeliveryRepository, publisher DeliveryPublisher) *DLQService {
	return &DLQService{
		apps:       apps,
		dlq:        dlq,
		deliveries: deliveries,
		publisher:  publisher,
	}
}

func (s *DLQService) List(ctx context.Context, orgID uint, appID, statusFilter string, limit, offset int) ([]dto.DLQResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	entries, err := s.dlq.ListByApp(ctx, app.ID, strings.TrimSpace(statusFilter), limit, offset)
	if err != nil {
		return nil, err
	}

	res := make([]dto.DLQResponse, 0, len(entries))
	for _, entry := range entries {
		res = append(res, toDLQResponse(entry))
	}
	return res, nil
}

func (s *DLQService) Get(ctx context.Context, orgID uint, appID, dlqID string) (*dto.DLQDetailResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	detail, err := s.findDLQDetail(ctx, app.ID, dlqID)
	if err != nil {
		return nil, err
	}

	attempts, err := s.deliveries.ListAttemptsByDelivery(ctx, detail.DeliveryID)
	if err != nil {
		return nil, err
	}

	history := make([]dto.DLQAttemptResponse, 0, len(attempts))
	for _, a := range attempts {
		history = append(history, dto.DLQAttemptResponse{
			AttemptNumber: a.AttemptNumber,
			Status:        a.Status,
			ResponseCode:  a.ResponseCode,
			ResponseBody:  a.ResponseBody,
			ErrorMessage:  a.ErrorMessage,
			DurationMs:    a.DurationMs,
			AttemptedAt:   a.AttemptedAt,
		})
	}

	return &dto.DLQDetailResponse{
		DLQResponse:     toDLQResponse(detail.DLQEntry),
		IdempotencyKey:  detail.IdempotencyKey,
		Payload:         detail.Payload,
		ResponseBody:    detail.ResponseBody,
		RetriedBy:       detail.RetriedBy,
		AttemptsHistory: history,
	}, nil
}

func (s *DLQService) Retry(ctx context.Context, userID, orgID uint, appID, dlqID string) error {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return err
	}

	detail, err := s.findDLQDetail(ctx, app.ID, dlqID)
	if err != nil {
		return err
	}

	if detail.Status == "recovered" || detail.Status == "requeued" {
		return apperror.ErrDLQAlreadyRecovered
	}
	if !detail.EndpointExists {
		return apperror.ErrEndpointNotFound
	}
	if !detail.EndpointActive {
		return apperror.ErrEndpointInactive
	}

	if err := s.dlq.PrepareManualRetry(ctx, detail.DLQID, detail.DeliveryID, userID); err != nil {
		return err
	}
	return s.publisher.PublishDelivery(ctx, detail.DeliveryID)
}

func (s *DLQService) findApp(ctx context.Context, orgID uint, appID string) (*models.Application, error) {
	app, err := s.apps.FindByAppID(ctx, orgID, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
	return app, err
}

func (s *DLQService) findDLQDetail(ctx context.Context, applicationID uint, dlqID string) (*repository.DLQDetail, error) {
	detail, err := s.dlq.FindDetailsByDLQID(ctx, applicationID, dlqID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrDLQNotFound
	}
	return detail, err
}

func toDLQResponse(entry repository.DLQEntry) dto.DLQResponse {
	return dto.DLQResponse{
		DLQID:        entry.DLQID,
		DeliveryID:   entry.DeliveryID,
		EventID:      entry.EventID,
		EventType:    entry.EventType,
		EndpointID:   entry.EndpointID,
		EndpointURL:  entry.EndpointURL,
		Status:       entry.Status,
		Attempts:     entry.Attempts,
		ResponseCode: entry.ResponseCode,
		LastError:    entry.LastError,
		FailedAt:     entry.FailedAt,
		RetriedAt:    entry.RetriedAt,
		RecoveredAt:  entry.RecoveredAt,
	}
}
