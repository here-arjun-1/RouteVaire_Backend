package handlers

import (
	"RouteVaire/internal/config"
	"RouteVaire/internal/dto"
	"RouteVaire/internal/security"
	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"
	"errors"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
	cfg         *config.Config
}

func NewAuthHandler(authService *services.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
	}
}

func (h *AuthHandler) SignUp(c *gin.Context) {
	var req dto.SignUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest(err.Error()))
		return
	}

	user, accessToken, refreshToken, err := h.authService.SignUp(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			response.Error(c, apperror.Conflict(err.Error()))
			return
		}
		response.Error(c, apperror.Internal("failed to create user"))
		return
	}

	security.SetAuthCookies(
		c,
		accessToken,
		refreshToken,
		h.cfg.JWTAccessTTL,
		h.cfg.JWTRefreshTTL,
		h.cfg.CookieDomain,
		h.cfg.CookieSecure,
		h.cfg.CookieSameSite,
	)

	response.Created(c, user)
}
