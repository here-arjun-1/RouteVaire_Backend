package middleware

import (
	"errors"
	"net/http"
	"slices"
	"strconv"

	"RouteVaire/internal/repository"
	"RouteVaire/pkg/apperror"
	"RouteVaire/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RequireOrgRole(memberships *repository.MembershipRepository, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
		if err != nil || orgID == 0 {
			response.Error(c, http.StatusBadRequest, "invalid organization id")
			c.Abort()
			return
		}

		membership, err := memberships.Find(c.Request.Context(), c.GetUint("user_id"), uint(orgID))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusForbidden, apperror.ErrForbidden.Error())
			c.Abort()
			return
		}
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "something went wrong")
			c.Abort()
			return
		}

		if !slices.Contains(roles, membership.Role) {
			response.Error(c, http.StatusForbidden, apperror.ErrForbidden.Error())
			c.Abort()
			return
		}

		c.Set("org_id", uint(orgID))
		c.Set("org_role", membership.Role)
		c.Next()
	}
}
