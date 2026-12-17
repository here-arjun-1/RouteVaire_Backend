package services

import (
	"context"
	"unicode/utf8"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"
)

type EventService struct {
	events *repository.EventRepository
}

func NewEventService(events *repository.EventRepository) *EventService {
	return &EventService{events: events}
}

func (s *EventService) Create(ctx context.Context, applicationID uint, req dto.CreateEventRequest) (*dto.EventResponse, bool, error) {
	if req.Payload[0] != '{' || !utf8.Valid(req.Payload) {
		return nil, false, apperror.ErrInvalidPayload
	}

	eventID, err := security.GenerateEventID()
	if err != nil {
		return nil, false, err
	}

	event := &models.Event{
		EventID:        eventID,
		ApplicationID:  applicationID,
		EventType:      req.EventType,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        req.Payload,
		Status:         "received",
	}
	created, err := s.events.Create(ctx, event)
	if err != nil {
		return nil, false, err
	}
	if !created {
		event, err = s.events.FindByIdempotencyKey(ctx, applicationID, req.IdempotencyKey)
		if err != nil {
			return nil, false, err
		}
	}

	return &dto.EventResponse{
		EventID:        event.EventID,
		EventType:      event.EventType,
		IdempotencyKey: event.IdempotencyKey,
		Status:         event.Status,
		CreatedAt:      event.CreatedAt,
	}, created, nil
}
