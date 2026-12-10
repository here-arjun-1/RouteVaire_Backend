package dto

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email,max=254,email_regex"`
	Password string `json:"password" binding:"required,min=8,max=72,strong_password"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254,email_regex"`
	Password string `json:"password" binding:"required,max=72"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required,hex_token"`
}

type EmailRequest struct {
	Email string `json:"email" binding:"required,email,max=254,email_regex"`
}

type VerifyOTPRequest struct {
	Email string `json:"email" binding:"required,email,max=254,email_regex"`
	OTP   string `json:"otp" binding:"required,otp_regex"`
}

type ResetPasswordRequest struct {
	ResetToken      string `json:"reset_token" binding:"required,hex_token"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72,strong_password"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword"`
}

type UserResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	IsVerified bool   `json:"is_verified"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
