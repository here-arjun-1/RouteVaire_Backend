package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type SubscriptionService struct {
	apps          *repository.AppRepository
	endpoints     *repository.EndpointRepository
	subscriptions *repository.SubscriptionRepository
}

func NewSubscriptionService(apps *repository.AppRepository, endpoints *repository.EndpointRepository, subscriptions *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{
		apps:          apps,
		endpoints:     endpoints,
		subscriptions: subscriptions,
	}
}

func (s *SubscriptionService) Create(ctx context.Context, userID, orgID uint, appID string, req dto.CreateSubscriptionRequest) (*dto.SubscriptionResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	endpointID := strings.TrimSpace(req.EndpointID)
	eventType := strings.TrimSpace(req.EventType)

	endpoint, err := s.findEndpoint(ctx, app.ID, endpointID)
	if err != nil {
		return nil, err
	}

	exists, err := s.subscriptions.Exists(ctx, app.ID, endpoint.ID, eventType)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrSubscriptionExists
	}

	subID, err := security.GenerateSubscriptionID()
	if err != nil {
		return nil, err
	}

	retryEnabled := true
	if req.RetryEnabled != nil {
		retryEnabled = *req.RetryEnabled
	}

	sub := &models.Subscription{
		SubscriptionID: subID,
		ApplicationID:  app.ID,
		EndpointID:     endpoint.ID,
		CreatedBy:      userID,
		EventType:      eventType,
		RetryEnabled:   retryEnabled,
		IsActive:       true,
	}
	if err := s.subscriptions.Create(ctx, sub); err != nil {
		return nil, err
	}

	return &dto.SubscriptionResponse{
		ID:              sub.ID,
		SubscriptionID:  sub.SubscriptionID,
		AppID:           app.AppID,
		ApplicationName: app.Name,
		EndpointID:      endpoint.EndpointID,
		EndpointURL:     endpoint.URL,
		EventType:       sub.EventType,
		RetryEnabled:    sub.RetryEnabled,
		IsActive:        sub.IsActive,
		CreatedAt:       sub.CreatedAt,
	}, nil
}

func (s *SubscriptionService) List(ctx context.Context, orgID uint, appID string) ([]dto.SubscriptionResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	subs, err := s.subscriptions.ListByApp(ctx, app.ID)
	if err != nil {
		return nil, err
	}

	res := []dto.SubscriptionResponse{}
	for _, sub := range subs {
		res = append(res, toSubscriptionResponse(app, sub))
	}
	return res, nil
}

func (s *SubscriptionService) Get(ctx context.Context, orgID uint, appID, subscriptionID string) (*dto.SubscriptionResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	details, err := s.findSubscriptionDetails(ctx, app.ID, subscriptionID)
	if err != nil {
		return nil, err
	}

	res := toSubscriptionResponse(app, *details)
	return &res, nil
}

func (s *SubscriptionService) Update(ctx context.Context, orgID uint, appID, subscriptionID string, req dto.UpdateSubscriptionRequest) (*dto.SubscriptionResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	sub, err := s.findSubscription(ctx, app.ID, subscriptionID)
	if err != nil {
		return nil, err
	}

	if req.RetryEnabled != nil {
		sub.RetryEnabled = *req.RetryEnabled
	}

	if req.IsActive != nil && *req.IsActive != sub.IsActive {
		sub.IsActive = *req.IsActive
		if sub.IsActive {
			sub.DisabledAt = nil
		} else {
			now := time.Now()
			sub.DisabledAt = &now
		}
	}

	if err := s.subscriptions.Save(ctx, sub); err != nil {
		return nil, err
	}

	details, err := s.findSubscriptionDetails(ctx, app.ID, subscriptionID)
	if err != nil {
		return nil, err
	}

	res := toSubscriptionResponse(app, *details)
	return &res, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, orgID uint, appID, subscriptionID string) error {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return err
	}

	sub, err := s.findSubscription(ctx, app.ID, subscriptionID)
	if err != nil {
		return err
	}

	return s.subscriptions.Delete(ctx, sub.ID)
}

func (s *SubscriptionService) findApp(ctx context.Context, orgID uint, appID string) (*models.Application, error) {
	app, err := s.apps.FindByAppID(ctx, orgID, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
	return app, err
}

func (s *SubscriptionService) findEndpoint(ctx context.Context, applicationID uint, endpointID string) (*models.WebhookEndpoint, error) {
	endpoint, err := s.endpoints.FindByEndpointID(ctx, applicationID, endpointID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrEndpointNotFound
	}
	return endpoint, err
}

func (s *SubscriptionService) findSubscription(ctx context.Context, applicationID uint, subscriptionID string) (*models.Subscription, error) {
	sub, err := s.subscriptions.FindBySubscriptionID(ctx, applicationID, subscriptionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrSubscriptionNotFound
	}
	return sub, err
}

func (s *SubscriptionService) findSubscriptionDetails(ctx context.Context, applicationID uint, subscriptionID string) (*repository.SubscriptionDetails, error) {
	details, err := s.subscriptions.FindDetailsBySubscriptionID(ctx, applicationID, subscriptionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrSubscriptionNotFound
	}
	return details, err
}

func toSubscriptionResponse(app *models.Application, sub repository.SubscriptionDetails) dto.SubscriptionResponse {
	return dto.SubscriptionResponse{
		ID:              sub.ID,
		SubscriptionID:  sub.SubscriptionID,
		AppID:           app.AppID,
		ApplicationName: app.Name,
		EndpointID:      sub.EndpointID,
		EndpointURL:     sub.EndpointURL,
		EventType:       sub.EventType,
		RetryEnabled:    sub.RetryEnabled,
		IsActive:        sub.IsActive,
		CreatedAt:       sub.CreatedAt,
	}
}
