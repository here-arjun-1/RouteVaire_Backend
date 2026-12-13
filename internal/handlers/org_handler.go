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

type OrgHandler struct {
	service *services.OrgService
}

func NewOrgHandler(service *services.OrgService) *OrgHandler {
	return &OrgHandler{service: service}
}

func (h *OrgHandler) Create(c *gin.Context) {
	var req dto.CreateOrgRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.GetUint("user_id"), req)
	switch {
	case errors.Is(err, apperror.ErrOrgNameTaken):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrInvalidOrgName):
		response.Error(c, http.StatusBadRequest, err.Error())
	case err != nil:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	default:
		response.Success(c, http.StatusCreated, res)
	}
}

func (h *OrgHandler) ListMine(c *gin.Context) {
	res, err := h.service.ListMyOrgs(c.Request.Context(), c.GetUint("user_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, res)
}
