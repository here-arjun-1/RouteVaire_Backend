package handlers

import (
	"errors"
	"net/http"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/services"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.service.Register(c.Request.Context(), req)
	if errors.Is(err, apperror.ErrEmailExists) {
		response.Error(c, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusCreated, gin.H{"message": "otp sent to email"})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.VerifyEmail(c.Request.Context(), req)
	if errors.Is(err, apperror.ErrInvalidOTP) {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) ResendOTP(c *gin.Context) {
	var req dto.EmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.service.ResendOTP(c.Request.Context(), req.Email)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "if the email exists, an otp has been sent"})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.EmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.service.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "if the email exists, an otp has been sent"})
}

func (h *AuthHandler) VerifyResetOTP(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	resetToken, err := h.service.VerifyResetOTP(c.Request.Context(), req)
	if errors.Is(err, apperror.ErrInvalidOTP) {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"reset_token": resetToken})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.service.ResetPassword(c.Request.Context(), req)
	if errors.Is(err, apperror.ErrInvalidToken) {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "password changed, please login"})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.Login(req)
	if errors.Is(err, apperror.ErrInvalidCredentials) {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	if errors.Is(err, apperror.ErrEmailNotVerified) {
		response.Error(c, http.StatusForbidden, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.Refresh(req.RefreshToken)
	if errors.Is(err, apperror.ErrInvalidToken) {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	err := h.service.Logout(req.RefreshToken)
	if errors.Is(err, apperror.ErrInvalidToken) {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, err := h.service.GetUser(c.GetUint("user_id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(c, http.StatusOK, dto.UserResponse{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		IsVerified: user.IsVerified,
	})
}
