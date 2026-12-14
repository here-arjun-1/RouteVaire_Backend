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

type AppHandler struct {
	service *services.AppService
}

func NewAppHandler(service *services.AppService) *AppHandler {
	return &AppHandler{service: service}
}

func (h *AppHandler) Register(c *gin.Context) {
	var req dto.RegisterAppRequest
	if !bindJSON(c, &req) {
		return
	}

	res, err := h.service.Register(c.Request.Context(), c.GetUint("user_id"), c.GetUint("org_id"), req)
	switch {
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
