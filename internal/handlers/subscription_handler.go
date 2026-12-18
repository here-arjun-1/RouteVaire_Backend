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

type SubscriptionHandler struct {
	service *services.SubscriptionService
}

func NewSubscriptionHandler(service *services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

func handleSubscriptionError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrAppNotFound), errors.Is(err, apperror.ErrEndpointNotFound), errors.Is(err, apperror.ErrSubscriptionNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrSubscriptionExists):
		response.Error(c, http.StatusConflict, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req dto.CreateSubscriptionRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), req)
	if err != nil {
		handleSubscriptionError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	res, err := h.service.List(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"))
	if err != nil {
		handleSubscriptionError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *SubscriptionHandler) Get(c *gin.Context) {
	res, err := h.service.Get(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("subId"))
	if err != nil {
		handleSubscriptionError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *SubscriptionHandler) Update(c *gin.Context) {
	var req dto.UpdateSubscriptionRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("subId"), req)
	if err != nil {
		handleSubscriptionError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	err := h.service.Delete(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("subId"))
	if err != nil {
		handleSubscriptionError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "subscription deleted"})
}
