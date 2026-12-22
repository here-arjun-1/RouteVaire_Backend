package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
)

type DLQHandler struct {
	service *services.DLQService
}

func NewDLQHandler(service *services.DLQService) *DLQHandler {
	return &DLQHandler{service: service}
}

func handleDLQError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrAppNotFound), errors.Is(err, apperror.ErrDLQNotFound), errors.Is(err, apperror.ErrEndpointNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrDLQAlreadyRecovered):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrEndpointInactive):
		response.Error(c, http.StatusBadRequest, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *DLQHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))

	res, err := h.service.List(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Query("status"), limit, offset)
	if err != nil {
		handleDLQError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *DLQHandler) Get(c *gin.Context) {
	res, err := h.service.Get(c.Request.Context(), c.GetUint("org_id"), c.Param("appId"), c.Param("dlqId"))
	if err != nil {
		handleDLQError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *DLQHandler) Retry(c *gin.Context) {
	err := h.service.Retry(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), c.Param("appId"), c.Param("dlqId"))
	if err != nil {
		handleDLQError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "delivery requeued for retry"})
}
