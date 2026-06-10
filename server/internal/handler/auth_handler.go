package handler

import (
	"errors"
	"net/http"

	"intern-energy-station/server/internal/middleware"
	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

const githubStateCookieName = "github_oauth_state"

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type demoLoginRequest struct {
	Role string `json:"role"`
}

func (api *API) login(ctx *gin.Context) {
	var request loginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, token, err := api.auth.Login(request.Email, request.Password)
	if err != nil {
		api.recordAudit(0, "login_failed", "auth", request.Email, ctx)
		status := http.StatusUnauthorized
		if errors.Is(err, service.ErrUserDisabled) {
			status = http.StatusForbidden
		}
		ctx.JSON(status, gin.H{"error": "邮箱或密码不正确"})
		return
	}
	api.setAccessTokenCookie(ctx, token)
	api.recordAudit(user.ID, "login_success", "auth", user.Email, ctx)
	ctx.JSON(http.StatusOK, gin.H{
		"user":    api.auth.ToDTO(user),
		"message": "登录成功",
	})
}

func (api *API) demoLogin(ctx *gin.Context) {
	var request demoLoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, token, err := api.auth.DemoLogin(request.Role)
	if err != nil {
		api.recordAudit(0, "login_failed", "demo-login", request.Role, ctx)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "演示登录不可用"})
		return
	}
	api.setAccessTokenCookie(ctx, token)
	api.recordAudit(user.ID, "login_success", "demo-login", user.Role, ctx)
	ctx.JSON(http.StatusOK, gin.H{
		"user":    api.auth.ToDTO(user),
		"message": "已进入" + roleLabel(user.Role) + "演示账号",
	})
}

func (api *API) logout(ctx *gin.Context) {
	var userID uint
	var userEmail string
	if token, err := ctx.Cookie(api.auth.CookieName()); err == nil && token != "" {
		if user, validateErr := api.auth.ValidateToken(token); validateErr == nil {
			userID = user.ID
			userEmail = user.Email
		}
	}
	api.clearAccessTokenCookie(ctx)
	if userID != 0 {
		api.recordAudit(userID, "logout", "auth", userEmail, ctx)
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "已退出登录"})
}

func (api *API) me(ctx *gin.Context) {
	user, ok := middleware.CurrentUser(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"user": api.auth.ToDTO(user)})
}

func (api *API) githubStart(ctx *gin.Context) {
	if !api.github.Configured() {
		ctx.Redirect(http.StatusFound, api.github.FailedURL("not_configured"))
		return
	}
	state, err := api.github.NewState()
	if err != nil {
		ctx.Redirect(http.StatusFound, api.github.FailedURL("state_failed"))
		return
	}
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(githubStateCookieName, state, 600, "/", "", api.auth.CookieSecure(), true)
	ctx.Redirect(http.StatusFound, api.github.AuthURL(state))
}

func (api *API) githubCallback(ctx *gin.Context) {
	state := ctx.Query("state")
	code := ctx.Query("code")
	expected, err := ctx.Cookie(githubStateCookieName)
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(githubStateCookieName, "", -1, "/", "", api.auth.CookieSecure(), true)
	if err != nil || state == "" || expected != state || code == "" {
		api.recordAudit(0, "github_login_failed", "github", "state_or_code_invalid", ctx)
		ctx.Redirect(http.StatusFound, api.github.FailedURL("state_failed"))
		return
	}
	profile, err := api.github.FetchProfile(code)
	if err != nil {
		api.recordAudit(0, "github_login_failed", "github", err.Error(), ctx)
		ctx.Redirect(http.StatusFound, api.github.FailedURL("token_failed"))
		return
	}
	user, err := api.auth.FindOrCreateGitHubUser(profile)
	if err != nil {
		api.recordAudit(0, "github_login_failed", "github", err.Error(), ctx)
		ctx.Redirect(http.StatusFound, api.github.FailedURL("user_pending"))
		return
	}
	token, err := api.auth.IssueToken(user)
	if err != nil {
		api.recordAudit(user.ID, "github_login_failed", "github", err.Error(), ctx)
		ctx.Redirect(http.StatusFound, api.github.FailedURL("token_failed"))
		return
	}
	api.setAccessTokenCookie(ctx, token)
	api.recordAudit(user.ID, "github_login_success", "github", user.Email, ctx)
	ctx.Redirect(http.StatusFound, api.github.SuccessURL())
}

func (api *API) listUsers(ctx *gin.Context) {
	users, err := api.auth.ListUsers()
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"users": users})
}

func (api *API) auditLogs(ctx *gin.Context) {
	logs, err := api.audit.List(100)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (api *API) setAccessTokenCookie(ctx *gin.Context, token string) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(api.auth.CookieName(), token, api.auth.CookieMaxAge(), "/", "", api.auth.CookieSecure(), true)
}

func (api *API) clearAccessTokenCookie(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(api.auth.CookieName(), "", -1, "/", "", api.auth.CookieSecure(), true)
}

func (api *API) recordAudit(userID uint, action, target, detail string, ctx *gin.Context) {
	if api.audit == nil {
		return
	}
	api.audit.Record(userID, action, target, detail, ctx.ClientIP(), ctx.Request.UserAgent())
}

func roleLabel(role string) string {
	return map[string]string{
		"intern":    "实习生",
		"mentor":    "导师",
		"hr":        "HR",
		"recruiter": "招聘",
		"admin":     "管理员",
	}[role]
}
