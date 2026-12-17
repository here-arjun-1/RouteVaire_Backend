package middleware

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"RouteVaire/internal/repository"
	"RouteVaire/internal/security"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func APIKeyAuth(keys *repository.APIKeyRepository, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawKey := c.GetHeader("X-API-Key")
		if rawKey == "" {
			response.Error(c, http.StatusUnauthorized, "missing api key")
			c.Abort()
			return
		}

		key, err := keys.FindActiveByHash(c.Request.Context(), security.HashToken(rawKey))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusUnauthorized, "invalid or revoked api key")
			c.Abort()
			return
		}
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "something went wrong")
			c.Abort()
			return
		}

		if !slices.Contains(strings.Split(key.Permissions, ","), permission) {
			response.Error(c, http.StatusForbidden, apperror.ErrForbidden.Error())
			c.Abort()
			return
		}

		_ = keys.UpdateLastUsed(c.Request.Context(), key.ID)

		c.Set("application_id", key.ApplicationID)
		c.Next()
	}
}
