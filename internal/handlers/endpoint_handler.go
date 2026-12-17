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

func handleEndpointError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrAppNotFound), errors.Is(err, apperror.ErrEndpointNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrEndpointURLExists):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrInvalidEndpointURL):
		response.Error(c, http.StatusBadRequest, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *EndpointHandler) Register(c *gin.Context) {
	var req dto.RegisterEndpointRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Register(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), req)
	if err != nil {
		handleEndpointError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *EndpointHandler) List(c *gin.Context) {
	res, err := h.service.List(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"))
	if err != nil {
		handleEndpointError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *EndpointHandler) Get(c *gin.Context) {
	res, err := h.service.Get(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("endpointId"))
	if err != nil {
		handleEndpointError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *EndpointHandler) Update(c *gin.Context) {
	var req dto.UpdateEndpointRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("endpointId"), req)
	if err != nil {
		handleEndpointError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *EndpointHandler) Delete(c *gin.Context) {
	err := h.service.Delete(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("endpointId"))
	if err != nil {
		handleEndpointError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "endpoint deleted"})
}
