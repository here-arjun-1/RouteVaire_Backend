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

type InviteHandler struct {
	service *services.InviteService
}

func NewInviteHandler(service *services.InviteService) *InviteHandler {
	return &InviteHandler{service: service}
}

func handleInviteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrInviteNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrInvalidInvite):
		response.Error(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperror.ErrAlreadyMember):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrForbidden):
		response.Error(c, http.StatusForbidden, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *InviteHandler) Create(c *gin.Context) {
	var req dto.CreateInviteRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.GetString("org_role"), c.GetUint("user_id"), c.GetUint("org_id"), req)
	if err != nil {
		handleInviteError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, res)
}

func (h *InviteHandler) List(c *gin.Context) {
	res, err := h.service.List(c.Request.Context(), c.GetUint("org_id"))
	if err != nil {
		handleInviteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *InviteHandler) Revoke(c *gin.Context) {
	inviteID, err := strconv.ParseUint(c.Param("inviteId"), 10, strconv.IntSize)
	if err != nil || inviteID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid invite id")
		return
	}
	if err := h.service.Revoke(c.Request.Context(), c.GetUint("org_id"), uint(inviteID)); err != nil {
		handleInviteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "invite cancelled"})
}

func (h *InviteHandler) Accept(c *gin.Context) {
	var req dto.AcceptInviteRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.Accept(c.Request.Context(), c.GetUint("user_id"), req.Code); err != nil {
		handleInviteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "you have joined the organization"})
}
