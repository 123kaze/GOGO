package middleware

import (
	"net/http"
	"strconv"

	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

func RequireInternAccess(permission *service.PermissionService, paramName string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := CurrentUser(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		id, err := strconv.ParseUint(ctx.Param(paramName), 10, 64)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if !permission.CanViewIntern(user, uint(id)) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		ctx.Next()
	}
}
