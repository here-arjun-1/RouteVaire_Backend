package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var (
	once sync.Once

	emailRegex     = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	otpRegex       = regexp.MustCompile(`^[0-9]{6}$`)
	tokenRegex     = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	eventTypeRegex = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)
	noSpaceRegex   = regexp.MustCompile(`^\S+$`)
	upperRegex     = regexp.MustCompile(`[A-Z]`)
	lowerRegex     = regexp.MustCompile(`[a-z]`)
	digitRegex     = regexp.MustCompile(`[0-9]`)
	specialRegex   = regexp.MustCompile(`[^a-zA-Z0-9\s]`)
)

func MustRegister() {
	once.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}
		rules := map[string]validator.Func{
			"email_regex":     validateEmailRegex,
			"strong_password": validateStrongPassword,
			"otp_regex":       validateOTPRegex,
			"hex_token":       validateHexToken,
			"http_url":        validateHTTPURL,
			"event_type":      validateEventType,
		}
		for tag, fn := range rules {
			if err := v.RegisterValidation(tag, fn); err != nil {
				panic(err)
			}
		}
	})
}

func validateEmailRegex(fl validator.FieldLevel) bool {
	return emailRegex.MatchString(fl.Field().String())
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	p := fl.Field().String()
	if len(p) < 8 || len(p) > 16 {
		return false
	}
	return noSpaceRegex.MatchString(p) &&
		upperRegex.MatchString(p) &&
		lowerRegex.MatchString(p) &&
		digitRegex.MatchString(p) &&
		specialRegex.MatchString(p)
}

func validateOTPRegex(fl validator.FieldLevel) bool {
	return otpRegex.MatchString(fl.Field().String())
}

func validateHexToken(fl validator.FieldLevel) bool {
	return tokenRegex.MatchString(fl.Field().String())
}

func validateEventType(fl validator.FieldLevel) bool {
	return eventTypeRegex.MatchString(fl.Field().String())
}

func validateHTTPURL(fl validator.FieldLevel) bool {
	u, err := url.ParseRequestURI(fl.Field().String())
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func FormatError(err error) string {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) && len(verrs) > 0 {
		fe := verrs[0]
		field := toSnakeCase(fe.Field())
		switch fe.Tag() {
		case "required":
			return fmt.Sprintf("%s is required", field)
		case "email", "email_regex":
			return "invalid email format"
		case "strong_password":
			return "password must be 8-16 characters with no spaces and include uppercase, lowercase, number, and special character"
		case "otp_regex":
			return "otp must be a 6-digit number"
		case "hex_token":
			return fmt.Sprintf("invalid %s format", field)
		case "min":
			return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
		case "max":
			return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
		case "eqfield":
			return fmt.Sprintf("%s must match %s", field, toSnakeCase(fe.Param()))
		case "oneof":
			return fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(fe.Param(), " ", ", "))
		case "event_type":
			return "event_type must be lowercase like payment.success"
		case "url", "http_url":
			return fmt.Sprintf("invalid %s format", field)
		default:
			return fmt.Sprintf("%s is invalid", field)
		}
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) {
		return "invalid json body"
	}

	return "invalid request body"
}

func toSnakeCase(s string) string {
	if strings.EqualFold(s, "OTP") {
		return "otp"
	}
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 {
			prevLower := unicode.IsLower(runes[i-1])
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if prevLower || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
