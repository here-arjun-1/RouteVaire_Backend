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

type EventHandler struct {
	service *services.EventService
}

func NewEventHandler(service *services.EventService) *EventHandler {
	return &EventHandler{service: service}
}

func (h *EventHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256*1024)

	var req dto.CreateEventRequest
	if !bindJSON(c, &req) {
		return
	}

	res, created, err := h.service.Create(c.Request.Context(), c.GetUint("application_id"), req)
	if errors.Is(err, apperror.ErrInvalidPayload) {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	if !created {
		response.Success(c, http.StatusOK, res)
		return
	}
	response.Success(c, http.StatusCreated, res)
}
