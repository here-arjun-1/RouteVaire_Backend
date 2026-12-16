package handlers

import (
	"errors"
	"net/http"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
)

type EndpointHandler struct {
	service *services.EndpointService
}

func NewEndpointHandler(service *services.EndpointService) *EndpointHandler {
	return &EndpointHandler{service: service}
}

func (h *EndpointHandler) Register(c *gin.Context) {
	var req dto.RegisterEndpointRequest
	if !bindJSON(c, &req) {
		return
	}

	res, err := h.service.Register(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), req)
	switch {
	case errors.Is(err, apperror.ErrAppNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrEndpointURLExists):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrInvalidEndpointURL):
		response.Error(c, http.StatusBadRequest, err.Error())
	case err != nil:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	default:
		response.Success(c, http.StatusCreated, res)
	}
}
