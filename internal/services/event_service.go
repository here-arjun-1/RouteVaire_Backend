package services

import (
	"context"
	"log"
	"unicode/utf8"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type DeliveryPublisher interface {
	PublishDelivery(ctx context.Context, deliveryID uint) error
}

type EventService struct {
	db               *gorm.DB
	events           *repository.EventRepository
	subscriptions    *repository.SubscriptionRepository
	deliveries       *repository.DeliveryRepository
	publisher        DeliveryPublisher
	retryMaxAttempts int
}

func NewEventService(db *gorm.DB, events *repository.EventRepository, subscriptions *repository.SubscriptionRepository, deliveries *repository.DeliveryRepository, publisher DeliveryPublisher, retryMaxAttempts int) *EventService {
	if retryMaxAttempts < 1 {
		retryMaxAttempts = 1
	}
	return &EventService{
		db:               db,
		events:           events,
		subscriptions:    subscriptions,
		deliveries:       deliveries,
		publisher:        publisher,
		retryMaxAttempts: retryMaxAttempts,
	}
}

func (s *EventService) Create(ctx context.Context, applicationID uint, req dto.CreateEventRequest) (*dto.EventResponse, bool, error) {
	if req.Payload[0] != '{' || !utf8.Valid(req.Payload) {
		return nil, false, apperror.ErrInvalidPayload
	}

	eventID, err := security.GenerateEventID()
	if err != nil {
		return nil, false, err
	}

	targets, err := s.subscriptions.FindActiveRoutingTargets(ctx, applicationID, req.EventType)
	if err != nil {
		return nil, false, err
	}

	status := "no_subscribers"
	if len(targets) > 0 {
		status = "routed"
	}

	event := &models.Event{
		EventID:        eventID,
		ApplicationID:  applicationID,
		EventType:      req.EventType,
		IdempotencyKey: req.IdempotencyKey,
		Payload:        req.Payload,
		Status:         status,
	}
	routedEndpoints := make([]string, 0, len(targets))
	deliveries := make([]models.Delivery, 0, len(targets))
	created := false

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		created, err = s.events.WithTx(tx).Create(ctx, event)
		if err != nil {
			return err
		}
		if !created || len(targets) == 0 {
			return nil
		}

		for _, target := range targets {
			maxAttempts := 1
			if target.RetryEnabled {
				maxAttempts = s.retryMaxAttempts
			}
			deliveries = append(deliveries, models.Delivery{
				EventID:      event.ID,
				EndpointID:   target.WebhookEndpointID,
				Status:       "pending",
				RetryEnabled: target.RetryEnabled,
				MaxAttempts:  maxAttempts,
			})
			routedEndpoints = append(routedEndpoints, target.EndpointID)
		}
		return s.deliveries.WithTx(tx).CreateMany(ctx, deliveries)
	})
	if err != nil {
		return nil, false, err
	}

	if created {
		for _, delivery := range deliveries {
			if err := s.publisher.PublishDelivery(ctx, delivery.ID); err != nil {
				log.Println("publish delivery failed: ", err)
			}
		}
	} else {
		event, err = s.events.FindByIdempotencyKey(ctx, applicationID, req.IdempotencyKey)
		if err != nil {
			return nil, false, err
		}
	}

	return &dto.EventResponse{
		EventID:         event.EventID,
		EventType:       event.EventType,
		IdempotencyKey:  event.IdempotencyKey,
		Status:          event.Status,
		RoutedEndpoints: routedEndpoints,
		CreatedAt:       event.CreatedAt,
	}, created, nil
}
