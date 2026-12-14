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

type AppHandler struct {
	service *services.AppService
}

func NewAppHandler(service *services.AppService) *AppHandler {
	return &AppHandler{service: service}
}

func (h *AppHandler) Register(c *gin.Context) {
	orgID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || orgID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid organization id")
		return
	}

	var req dto.RegisterAppRequest
	if !bindJSON(c, &req) {
		return
	}

	res, err := h.service.Register(c.Request.Context(), c.GetUint("user_id"), uint(orgID), req)
	switch {
	case errors.Is(err, apperror.ErrForbidden):
		response.Error(c, http.StatusForbidden, err.Error())
	case errors.Is(err, apperror.ErrOrgNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrAppNameTaken):
		response.Error(c, http.StatusConflict, err.Error())
	case err != nil:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	default:
		response.Success(c, http.StatusCreated, res)
	}
}
