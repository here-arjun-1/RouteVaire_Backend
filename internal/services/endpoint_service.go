package services

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"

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
	app, err := s.apps.FindByAppID(ctx, orgID, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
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

	endpoint := &models.WebhookEndpoint{
		EndpointID:    endpointID,
		ApplicationID: app.ID,
		CreatedBy:     userID,
		URL:           rawURL,
		Description:   description,
		IsActive:      true,
	}
	if err := s.endpoints.Create(ctx, endpoint); err != nil {
		return nil, err
	}

	return &dto.EndpointResponse{
		ID:            endpoint.ID,
		EndpointID:    endpoint.EndpointID,
		ApplicationID: endpoint.ApplicationID,
		URL:           endpoint.URL,
		Description:   endpoint.Description,
		IsActive:      endpoint.IsActive,
		CreatedAt:     endpoint.CreatedAt,
	}, nil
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
