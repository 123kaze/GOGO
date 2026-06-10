package handler

import (
	"net/http"
	"strconv"

	"intern-energy-station/server/internal/middleware"

	"github.com/gin-gonic/gin"
)

func (api *API) requireInternAccess() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := middleware.CurrentUser(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		id, err := parseIDParam(ctx, "id")
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if !api.permission.CanViewIntern(user, id) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		ctx.Next()
	}
}

func (api *API) requireGrowthPathAccess() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := middleware.CurrentUser(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		id, err := parseIDParam(ctx, "id")
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if !api.permission.CanViewGrowthPath(user, id) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		ctx.Next()
	}
}

func (api *API) requireFitAccess() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user, ok := middleware.CurrentUser(ctx)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		id, err := parseIDParam(ctx, "id")
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if !api.permission.CanViewFitAnalysis(user, id) {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		ctx.Next()
	}
}

func (api *API) currentUser(ctx *gin.Context) (middlewareUser, bool) {
	user, ok := middleware.CurrentUser(ctx)
	return middlewareUser{ID: user.ID, Role: user.Role, Email: user.Email, Name: user.Name}, ok
}

type middlewareUser struct {
	ID    uint
	Role  string
	Email string
	Name  string
}

func parseIDParam(ctx *gin.Context, key string) (uint, error) {
	raw := ctx.Param(key)
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(value), nil
}
