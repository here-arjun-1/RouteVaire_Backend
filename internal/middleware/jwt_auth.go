package middleware

import (
	"net/http"
	"strings"

	"RouteVaire/internal/security"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
)

func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			response.Error(c, http.StatusUnauthorized, "missing token")
			c.Abort()
			return
		}
		claims, err := security.ParseAccessToken(secret, tokenString)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
