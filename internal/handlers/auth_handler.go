package handlers

import (
	"errors"
	"net/http"

	"RouteVaire/internal/dto"
	"RouteVaire/internal/services"
	"RouteVaire/internal/validation"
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

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.Error(c, http.StatusBadRequest, validation.FormatError(err))
		return false
	}
	return true
}

func setRefreshCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("refresh_token", token, 7*24*60*60, "/api/v1/auth", "", true, true)
}

func clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("refresh_token", "", -1, "/api/v1/auth", "", true, true)
}

func handleOTPError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperror.ErrEmailExists):
		response.Error(c, http.StatusConflict, err.Error())
	case errors.Is(err, apperror.ErrInvalidOTP):
		response.Error(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperror.ErrOTPMaxAttempts), errors.Is(err, apperror.ErrOTPCooldown):
		response.Error(c, http.StatusTooManyRequests, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.Register(c.Request.Context(), req); err != nil {
		handleOTPError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, gin.H{"message": "otp sent to email"})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.VerifyEmail(c.Request.Context(), req)
	if err != nil {
		handleOTPError(c, err)
		return
	}
	setRefreshCookie(c, res.RefreshToken)
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) ResendOTP(c *gin.Context) {
	var req dto.EmailRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.ResendOTP(c.Request.Context(), req.Email); err != nil {
		handleOTPError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "if the email exists, an otp has been sent"})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.EmailRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.service.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		handleOTPError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "if the email exists, an otp has been sent"})
}

func (h *AuthHandler) VerifyResetOTP(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if !bindJSON(c, &req) {
		return
	}
	resetToken, err := h.service.VerifyResetOTP(c.Request.Context(), req)
	if err != nil {
		handleOTPError(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{"reset_token": resetToken})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if !bindJSON(c, &req) {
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
	if !bindJSON(c, &req) {
		return
	}
	res, err := h.service.Login(c.Request.Context(), req)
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
	setRefreshCookie(c, res.RefreshToken)
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		response.Error(c, http.StatusUnauthorized, apperror.ErrInvalidToken.Error())
		return
	}
	res, err := h.service.Refresh(c.Request.Context(), refreshToken)
	if errors.Is(err, apperror.ErrInvalidToken) {
		clearRefreshCookie(c)
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "something went wrong")
		return
	}
	setRefreshCookie(c, res.RefreshToken)
	response.Success(c, http.StatusOK, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		response.Error(c, http.StatusUnauthorized, apperror.ErrInvalidToken.Error())
		return
	}
	err = h.service.Logout(c.Request.Context(), refreshToken)
	clearRefreshCookie(c)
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
	user, err := h.service.GetUser(c.Request.Context(), c.GetUint("user_id"))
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
