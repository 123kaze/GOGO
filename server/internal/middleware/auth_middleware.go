package middleware

import (
	"net/http"
	"strings"

	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

const currentUserKey = "currentUser"

func Auth(authService *service.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := tokenFromRequest(ctx, authService.CookieName())
		if token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		user, err := authService.ValidateToken(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
			return
		}
		ctx.Set(currentUserKey, user)
		ctx.Next()
	}
}

func CurrentUser(ctx *gin.Context) (model.User, bool) {
	value, exists := ctx.Get(currentUserKey)
	if !exists {
		return model.User{}, false
	}
	user, ok := value.(model.User)
	return user, ok
}

func tokenFromRequest(ctx *gin.Context, cookieName string) string {
	if cookieToken, err := ctx.Cookie(cookieName); err == nil && cookieToken != "" {
		return cookieToken
	}
	header := ctx.GetHeader("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}
	return ""
}
