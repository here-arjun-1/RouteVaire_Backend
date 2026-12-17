package services

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type EndpointService struct {
	apps      *repository.AppRepository
	endpoints *repository.EndpointRepository
}

func NewEndpointService(apps *repository.AppRepository, endpoints *repository.EndpointRepository) *EndpointService {
	return &EndpointService{
		apps:      apps,
		endpoints: endpoints,
	}
}

func (s *EndpointService) Register(ctx context.Context, userID, orgID uint, appID string, req dto.RegisterEndpointRequest) (*dto.EndpointResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	rawURL := strings.TrimSpace(req.URL)
	description := strings.TrimSpace(req.Description)

	if err := validateEndpointURL(rawURL, app.Environment); err != nil {
		return nil, err
	}

	exists, err := s.endpoints.ExistsByAppAndURL(ctx, app.ID, rawURL)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrEndpointURLExists
	}

	endpointID, err := security.GenerateEndpointID()
	if err != nil {
		return nil, err
	}

	secret, err := security.GenerateEndpointSecret()
	if err != nil {
		return nil, err
	}

	endpoint := &models.WebhookEndpoint{
		EndpointID:    endpointID,
		ApplicationID: app.ID,
		CreatedBy:     userID,
		URL:           rawURL,
		Description:   description,
		Secret:        secret,
		IsActive:      true,
	}
	if err := s.endpoints.Create(ctx, endpoint); err != nil {
		return nil, err
	}

	res := toEndpointResponse(*endpoint)
	res.Secret = secret
	return &res, nil
}

func (s *EndpointService) List(ctx context.Context, orgID uint, appID string) ([]dto.EndpointResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	endpoints, err := s.endpoints.ListByApp(ctx, app.ID)
	if err != nil {
		return nil, err
	}

	res := []dto.EndpointResponse{}
	for _, endpoint := range endpoints {
		res = append(res, toEndpointResponse(endpoint))
	}
	return res, nil
}

func (s *EndpointService) Get(ctx context.Context, orgID uint, appID, endpointID string) (*dto.EndpointResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	endpoint, err := s.findEndpoint(ctx, app.ID, endpointID)
	if err != nil {
		return nil, err
	}

	res := toEndpointResponse(*endpoint)
	return &res, nil
}

func (s *EndpointService) Update(ctx context.Context, orgID uint, appID, endpointID string, req dto.UpdateEndpointRequest) (*dto.EndpointResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	endpoint, err := s.findEndpoint(ctx, app.ID, endpointID)
	if err != nil {
		return nil, err
	}

	if req.URL != nil && *req.URL != endpoint.URL {
		if err := validateEndpointURL(*req.URL, app.Environment); err != nil {
			return nil, err
		}
		exists, err := s.endpoints.ExistsByAppAndURL(ctx, app.ID, *req.URL)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, apperror.ErrEndpointURLExists
		}
		endpoint.URL = *req.URL
	}

	if req.Description != nil {
		endpoint.Description = strings.TrimSpace(*req.Description)
	}

	if req.IsActive != nil && *req.IsActive != endpoint.IsActive {
		endpoint.IsActive = *req.IsActive
		if endpoint.IsActive {
			endpoint.DisabledAt = nil
		} else {
			now := time.Now()
			endpoint.DisabledAt = &now
		}
	}

	if err := s.endpoints.Save(ctx, endpoint); err != nil {
		return nil, err
	}

	res := toEndpointResponse(*endpoint)
	return &res, nil
}

func (s *EndpointService) Delete(ctx context.Context, orgID uint, appID, endpointID string) error {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return err
	}

	endpoint, err := s.findEndpoint(ctx, app.ID, endpointID)
	if err != nil {
		return err
	}
	return s.endpoints.Delete(ctx, endpoint.ID)
}

func (s *EndpointService) findApp(ctx context.Context, orgID uint, appID string) (*models.Application, error) {
	app, err := s.apps.FindByAppID(ctx, orgID, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
	return app, err
}

func (s *EndpointService) findEndpoint(ctx context.Context, applicationID uint, endpointID string) (*models.WebhookEndpoint, error) {
	endpoint, err := s.endpoints.FindByEndpointID(ctx, applicationID, endpointID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrEndpointNotFound
	}
	return endpoint, err
}

func toEndpointResponse(endpoint models.WebhookEndpoint) dto.EndpointResponse {
	return dto.EndpointResponse{
		ID:            endpoint.ID,
		EndpointID:    endpoint.EndpointID,
		ApplicationID: endpoint.ApplicationID,
		URL:           endpoint.URL,
		Description:   endpoint.Description,
		IsActive:      endpoint.IsActive,
		CreatedAt:     endpoint.CreatedAt,
	}
}

func validateEndpointURL(rawURL, env string) error {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return apperror.ErrInvalidEndpointURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return apperror.ErrInvalidEndpointURL
	}
	if env == "production" && u.Scheme != "https" {
		return apperror.ErrInvalidEndpointURL
	}

	host := strings.ToLower(u.Hostname())
	if host == "" {
		return apperror.ErrInvalidEndpointURL
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return apperror.ErrInvalidEndpointURL
	}

	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return apperror.ErrInvalidEndpointURL
		}
	}

	return nil
}
