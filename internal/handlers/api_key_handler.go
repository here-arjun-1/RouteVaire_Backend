package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
)

type APIKeyHandler struct {
	service *services.APIKeyService
}

func NewAPIKeyHandler(service *services.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{service: service}
}

func handleAPIKeyError(c *gin.Context, err error) {
	if errors.Is(err, apperror.ErrAppNotFound) || errors.Is(err, apperror.ErrAPIKeyNotFound) {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Error(c, http.StatusInternalServerError, "something went wrong")
}

func parseKeyID(c *gin.Context) (uint, bool) {
	keyID, err := strconv.ParseUint(c.Param("keyId"), 10, strconv.IntSize)
	if err != nil || keyID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid api key id")
		return 0, false
	}
	return uint(keyID), true
}

func (h *APIKeyHandler) Create(c *gin.Context) {
	var req dto.CreateAPIKeyRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), req)
	if err != nil {
		handleAPIKeyError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *APIKeyHandler) List(c *gin.Context) {
	res, err := h.service.List(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"))
	if err != nil {
		handleAPIKeyError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *APIKeyHandler) Rotate(c *gin.Context) {
	keyID, ok := parseKeyID(c)
	if !ok {
		return
	}
	res, err := h.service.Rotate(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), keyID)
	if err != nil {
		handleAPIKeyError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *APIKeyHandler) Revoke(c *gin.Context) {
	keyID, ok := parseKeyID(c)
	if !ok {
		return
	}
	err := h.service.Revoke(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), keyID)
	if err != nil {
		handleAPIKeyError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "api key revoked"})
}
