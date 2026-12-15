package services

import (
	"context"
	"errors"
	"strings"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/models"
	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"

	"gorm.io/gorm"
)

type APIKeyService struct {
	db   *gorm.DB
	apps *repository.AppRepository
	keys *repository.APIKeyRepository
}

func NewAPIKeyService(db *gorm.DB, apps *repository.AppRepository, keys *repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{db: db, apps: apps, keys: keys}
}

func (s *APIKeyService) Create(ctx context.Context, userID, orgID uint, appID string, req dto.CreateAPIKeyRequest) (*dto.APIKeyResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}
	return s.createKey(ctx, s.keys, userID, app.ID, strings.TrimSpace(req.Name))
}

func (s *APIKeyService) List(ctx context.Context, orgID uint, appID string) ([]dto.APIKeyResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	keys, err := s.keys.ListByApp(ctx, app.ID)
	if err != nil {
		return nil, err
	}

	res := []dto.APIKeyResponse{}
	for _, key := range keys {
		res = append(res, toAPIKeyResponse(key))
	}
	return res, nil
}

func (s *APIKeyService) Rotate(ctx context.Context, userID, orgID uint, appID string, keyID uint) (*dto.APIKeyResponse, error) {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return nil, err
	}

	oldKey, err := s.keys.FindActive(ctx, app.ID, keyID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAPIKeyNotFound
	}
	if err != nil {
		return nil, err
	}

	var res *dto.APIKeyResponse
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txKeys := s.keys.WithTx(tx)

		revoked, err := txKeys.Revoke(ctx, app.ID, keyID)
		if err != nil {
			return err
		}
		if !revoked {
			return apperror.ErrAPIKeyNotFound
		}

		res, err = s.createKey(ctx, txKeys, userID, app.ID, oldKey.Name)
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *APIKeyService) Revoke(ctx context.Context, orgID uint, appID string, keyID uint) error {
	app, err := s.findApp(ctx, orgID, appID)
	if err != nil {
		return err
	}

	revoked, err := s.keys.Revoke(ctx, app.ID, keyID)
	if err != nil {
		return err
	}
	if !revoked {
		return apperror.ErrAPIKeyNotFound
	}
	return nil
}

func (s *APIKeyService) findApp(ctx context.Context, orgID uint, appID string) (*models.Application, error) {
	app, err := s.apps.FindByAppID(ctx, orgID, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrAppNotFound
	}
	return app, err
}

func (s *APIKeyService) createKey(ctx context.Context, keys *repository.APIKeyRepository, userID, applicationID uint, name string) (*dto.APIKeyResponse, error) {
	rawKey, err := security.GeneratePrefixedID("rv_", 32)
	if err != nil {
		return nil, err
	}

	key := &models.APIKey{
		ApplicationID: applicationID,
		CreatedBy:     userID,
		Name:          name,
		KeyPrefix:     rawKey[:11],
		KeyHash:       security.HashToken(rawKey),
		Permissions:   "events:write",
	}
	if err := keys.Create(ctx, key); err != nil {
		return nil, err
	}

	res := toAPIKeyResponse(*key)
	res.Key = rawKey
	return &res, nil
}

func toAPIKeyResponse(key models.APIKey) dto.APIKeyResponse {
	return dto.APIKeyResponse{
		ID:          key.ID,
		Name:        key.Name,
		KeyPrefix:   key.KeyPrefix,
		Permissions: key.Permissions,
		RevokedAt:   key.RevokedAt,
		CreatedAt:   key.CreatedAt,
	}
}
