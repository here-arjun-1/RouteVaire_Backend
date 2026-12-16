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

func handleMemberError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrMemberNotFound):
		response.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrCannotChangeOwner), errors.Is(err, apperror.ErrForbidden):
		response.Error(c, http.StatusForbidden, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func parseMemberID(c *gin.Context) (uint, bool) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, strconv.IntSize)
	if err != nil || userID == 0 {
		response.Error(c, http.StatusBadRequest, "invalid user id")
		return 0, false
	}
	return uint(userID), true
}

func (h *OrgHandler) ListMembers(c *gin.Context) {
	res, err := h.service.ListMembers(c.Request.Context(), c.GetUint("org_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *OrgHandler) UpdateMemberRole(c *gin.Context) {
	userID, ok := parseMemberID(c)
	if !ok {
		return
	}
	var req dto.UpdateMemberRoleRequest
	if !bindJSON(c, &req) {
		return
	}
	err := h.service.UpdateMemberRole(c.Request.Context(), c.GetString("org_role"), c.GetUint("org_id"), userID, req)
	if err != nil {
		handleMemberError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "member role updated"})
}

func (h *OrgHandler) RemoveMember(c *gin.Context) {
	userID, ok := parseMemberID(c)
	if !ok {
		return
	}
	err := h.service.RemoveMember(c.Request.Context(), c.GetString("org_role"), c.GetUint("org_id"), userID)
	if err != nil {
		handleMemberError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "member removed"})
}
