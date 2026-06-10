package handler

import (
	"net/http"
	"strconv"

	"intern-energy-station/server/internal/middleware"
	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

type API struct {
	service    *service.AppService
	auth       *service.AuthService
	github     *service.GitHubOAuthService
	permission *service.PermissionService
	audit      *service.AuditService
}

func New(appService *service.AppService, authService *service.AuthService, github *service.GitHubOAuthService, permission *service.PermissionService, audit *service.AuditService) *API {
	return &API{service: appService, auth: authService, github: github, permission: permission, audit: audit}
}

func (api *API) Register(router *gin.Engine) {
	group := router.Group("/api")
	group.GET("/health", api.health)
	group.POST("/auth/login", api.login)
	group.POST("/auth/logout", api.logout)
	group.POST("/auth/demo-login", api.demoLogin)
	group.GET("/auth/github/start", api.githubStart)
	group.GET("/auth/github/callback", api.githubCallback)

	protected := group.Group("")
	protected.Use(middleware.Auth(api.auth))
	protected.GET("/auth/me", api.me)
	protected.GET("/users/me", api.me)
	protected.GET("/users", middleware.RequireRole(model.RoleAdmin, model.RoleHR), api.listUsers)
	protected.GET("/audit-logs", middleware.RequireRole(model.RoleAdmin), api.auditLogs)
	protected.GET("/bootstrap", api.bootstrap)
	protected.POST("/demo/reset", middleware.RequireRole(model.RoleAdmin), api.resetDemo)
	protected.GET("/interns", api.listInterns)
	protected.GET("/interns/:id", api.requireInternAccess(), api.getIntern)
	protected.GET("/interns/:id/growth-path", api.requireGrowthPathAccess(), api.growthPath)
	protected.GET("/interns/:id/evidence", api.requireInternAccess(), api.evidence)
	protected.POST("/interns/:id/actions", api.requireInternAccess(), api.createRoleAction)
	protected.GET("/interns/:id/evaluation-summary", api.requireInternAccess(), api.evaluationSummary)
	protected.GET("/interns/:id/artifacts", api.requireInternAccess(), api.listArtifacts)
	protected.POST("/interns/:id/artifacts", api.createArtifact)
	protected.PATCH("/artifacts/:id/review", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.reviewArtifact)
	protected.GET("/interns/:id/mentor-reviews", api.requireGrowthPathAccess(), api.mentorReviews)
	protected.POST("/interns/:id/mentor-reviews", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.createMentorReview)
	protected.POST("/interns/:id/mentor-reviews/draft", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.draftMentorReview)
	protected.GET("/interns/:id/hr-reviews", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.hrReviews)
	protected.POST("/interns/:id/hr-reviews", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.createHRReview)
	protected.GET("/talent-pool", middleware.RequireRole(model.RoleRecruiter, model.RoleHR, model.RoleAdmin), api.listTalentPool)
	protected.GET("/interns/:id/talent-pool", middleware.RequireRole(model.RoleRecruiter, model.RoleHR, model.RoleAdmin), api.talentPoolDetail)
	protected.POST("/interns/:id/talent-pool/decision", middleware.RequireRole(model.RoleRecruiter, model.RoleHR, model.RoleAdmin), api.talentPoolDecision)
	protected.POST("/interns/:id/calibrations", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.createCalibration)
	protected.GET("/interns/:id/calibrations", middleware.RequireRole(model.RoleRecruiter, model.RoleHR, model.RoleAdmin), api.listCalibrations)
	protected.POST("/calibrations/:id/comments", api.addCalibrationComment)
	protected.PATCH("/calibrations/:id/complete", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.completeCalibration)
	protected.GET("/interns/:id/fit-analysis", api.requireFitAccess(), api.fitAnalysis)
	protected.POST("/interns/:id/fit-analysis/regenerate", api.requireFitAccess(), api.fitAnalysis)
	protected.POST("/interns/:id/hr-intervention-advice", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.hrInterventionAdvice)
	protected.GET("/dashboard/hr", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.hrDashboard)
	protected.GET("/dashboard/recruiter", middleware.RequireRole(model.RoleRecruiter, model.RoleHR, model.RoleAdmin), api.recruiterDashboard)
	protected.POST("/weekly-reports", api.submitWeeklyReport)
	protected.POST("/weekly-reports/:id/ai-summary", api.regenerateWeeklySummary)
	protected.GET("/interns/:id/weekly-reports", api.requireGrowthPathAccess(), api.weeklyReports)
	protected.POST("/mentor-feedbacks/draft", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.mentorFeedbackDraft)
	protected.POST("/mentor-feedbacks", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.mentorFeedbackDraft)
	protected.PATCH("/mentor-feedbacks/:id/confirm", middleware.RequireRole(model.RoleMentor, model.RoleHR, model.RoleAdmin), api.confirmMentorFeedback)
	protected.GET("/interns/:id/mentor-feedbacks", api.requireGrowthPathAccess(), api.mentorFeedbacks)
	protected.PATCH("/interventions/:id/status", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.updateInterventionStatus)
	protected.POST("/interventions/:id/generate", middleware.RequireRole(model.RoleHR, model.RoleAdmin), api.generateIntervention)
}

func (api *API) health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "intern-energy-station-api",
		"version": "1.0.0",
	})
}

func (api *API) bootstrap(ctx *gin.Context) {
	user, _ := middleware.CurrentUser(ctx)
	interns, err := api.service.ListInterns("", "")
	if err != nil {
		writeError(ctx, err)
		return
	}
	interns = api.permission.FilterInternsForUser(user, interns)
	var dashboard any
	if api.permission.CanViewHRDashboard(user) {
		nextDashboard, err := api.service.HRDashboard()
		if err != nil {
			writeError(ctx, err)
			return
		}
		dashboard = nextDashboard
	}
	ctx.JSON(http.StatusOK, gin.H{
		"interns":     interns,
		"hrDashboard": dashboard,
		"disclaimer":  service.Disclaimer,
	})
}

func (api *API) resetDemo(ctx *gin.Context) {
	user, _ := middleware.CurrentUser(ctx)
	result, err := api.service.ResetDemoData()
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "reset_demo_data", "demo", "reset 20 interns", ctx)
	ctx.JSON(http.StatusOK, result)
}

func (api *API) listInterns(ctx *gin.Context) {
	user, _ := middleware.CurrentUser(ctx)
	interns, err := api.service.ListInterns(ctx.Query("position"), ctx.Query("riskLevel"))
	if err != nil {
		writeError(ctx, err)
		return
	}
	interns = api.permission.FilterInternsForUser(user, interns)
	ctx.JSON(http.StatusOK, interns)
}

func (api *API) getIntern(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	intern, err := api.service.GetIntern(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, intern)
}

func (api *API) growthPath(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	intern, err := api.service.GetIntern(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":   intern.ID,
		"phasePlan":  intern.PhasePlan,
		"disclaimer": service.Disclaimer,
	})
}

func (api *API) evidence(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	intern, err := api.service.GetIntern(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":         intern.ID,
		"riskEvidence":     intern.RiskEvidence,
		"fitEvidence":      intern.FitEvidence,
		"interventionPlan": intern.InterventionPlan,
		"disclaimer":       service.Disclaimer,
	})
}

func (api *API) hrDashboard(ctx *gin.Context) {
	dashboard, err := api.service.HRDashboard()
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dashboard)
}

func (api *API) recruiterDashboard(ctx *gin.Context) {
	user, _ := middleware.CurrentUser(ctx)
	interns, err := api.service.ListInterns("", "")
	if err != nil {
		writeError(ctx, err)
		return
	}
	interns = api.permission.FilterInternsForUser(user, interns)
	ctx.JSON(http.StatusOK, gin.H{
		"candidates": interns,
		"disclaimer": service.Disclaimer,
	})
}

type weeklyReportRequest struct {
	InternID  uint   `json:"internId"`
	Week      string `json:"week"`
	Content   string `json:"content"`
	SelfScore int    `json:"selfScore"`
}

func (api *API) submitWeeklyReport(ctx *gin.Context) {
	var request weeklyReportRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanSubmitWeeklyReport(user, request.InternID) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	result, err := api.service.SubmitWeeklyReport(request.InternID, request.Week, request.Content, request.SelfScore)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "submit_weekly_report", "intern:"+strconv.Itoa(int(request.InternID)), "selfScore="+strconv.Itoa(request.SelfScore), ctx)
	ctx.JSON(http.StatusCreated, gin.H{
		"id":            result.Report.ID,
		"internId":      result.Report.InternID,
		"report":        result.Report,
		"aiSummary":     result.AISummary,
		"aiSignals":     result.AISignals,
		"aiTrace":       result.AITrace,
		"updatedIntern": result.UpdatedIntern,
		"fitAnalysis":   result.FitAnalysis,
		"scorecard":     result.Scorecard,
		"disclaimer":    result.Disclaimer,
	})
}

func (api *API) regenerateWeeklySummary(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message":    "周报在提交时已由规则引擎生成总结；Demo 阶段无需重新调用外部模型。",
		"disclaimer": service.Disclaimer,
	})
}

func (api *API) weeklyReports(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	reports, err := api.service.ListWeeklyReports(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":   id,
		"reports":    reports,
		"disclaimer": service.Disclaimer,
	})
}

type feedbackRequest struct {
	InternID    uint   `json:"internId"`
	MentorName  string `json:"mentorName"`
	Observation string `json:"observation"`
}

func (api *API) mentorFeedbackDraft(ctx *gin.Context) {
	var request feedbackRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanCreateMentorFeedback(user, request.InternID) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	result, err := api.service.CreateMentorFeedbackDraft(request.InternID, request.MentorName, request.Observation)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"id":                result.Feedback.ID,
		"internId":          result.Feedback.InternID,
		"aiDraft":           result.Feedback.AIDraft,
		"threePartFeedback": result.ThreePartFeedback,
		"mentorTalkScript":  result.MentorTalkScript,
		"riskReminder":      result.RiskReminder,
		"evidenceUsed":      result.EvidenceUsed,
		"aiTrace":           result.AITrace,
		"confirmed":         result.Feedback.Confirmed,
		"disclaimer":        result.Disclaimer,
	})
}

func (api *API) confirmMentorFeedback(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	feedback, err := api.service.GetMentorFeedback(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	if !api.permission.CanConfirmMentorFeedback(user, feedback.InternID) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	result, err := api.service.ConfirmMentorFeedback(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "confirm_mentor_feedback", "feedback:"+strconv.Itoa(int(id)), "intern="+strconv.Itoa(int(result.Feedback.InternID)), ctx)
	ctx.JSON(http.StatusOK, gin.H{
		"id":            result.Feedback.ID,
		"internId":      result.Feedback.InternID,
		"feedback":      result.Feedback,
		"confirmed":     result.Feedback.Confirmed,
		"status":        result.Message,
		"message":       result.Message,
		"updatedIntern": result.UpdatedIntern,
		"disclaimer":    result.Disclaimer,
	})
}

func (api *API) mentorFeedbacks(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	feedbacks, err := api.service.ListMentorFeedbacks(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":   id,
		"feedbacks":  feedbacks,
		"disclaimer": service.Disclaimer,
	})
}

type interventionStatusRequest struct {
	Status string `json:"status"`
}

func (api *API) updateInterventionStatus(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	var request interventionStatusRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	result, err := api.service.UpdateInterventionStatus(id, request.Status)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "update_intervention_status", "intern:"+strconv.Itoa(int(id)), request.Status, ctx)
	ctx.JSON(http.StatusOK, gin.H{
		"internId":       result.InternID,
		"status":         result.Status,
		"owner":          result.Owner,
		"nextCheckPoint": result.NextCheckPoint,
		"updatedIntern":  result.UpdatedIntern,
		"hrDashboard":    result.HRDashboard,
		"disclaimer":     result.Disclaimer,
	})
}

func (api *API) generateIntervention(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	intern, err := api.service.GetIntern(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":     id,
		"intervention": intern.InterventionPlan,
		"disclaimer":   service.Disclaimer,
	})
}

func (api *API) hrInterventionAdvice(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	advice, err := api.service.HRInterventionAdvice(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, advice)
}

func (api *API) fitAnalysis(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	analysis, err := api.service.FitAnalysis(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "view_fit_analysis", "intern:"+strconv.Itoa(int(id)), analysis.Name, ctx)
	ctx.JSON(http.StatusOK, analysis)
}

func (api *API) evaluationSummary(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	summary, err := api.service.EvaluationSummary(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, summary)
}

func (api *API) createRoleAction(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	var input service.RoleActionInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := api.service.CreateRoleAction(id, user, input)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "create_role_action", "intern:"+strconv.Itoa(int(id)), input.ActionType, ctx)
	ctx.JSON(http.StatusCreated, result)
}

func (api *API) listArtifacts(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	items, err := api.service.ListWorkArtifacts(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"artifacts": items, "disclaimer": service.Disclaimer})
}

func (api *API) createArtifact(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanSubmitArtifact(user, id) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var artifact model.WorkArtifact
	if err := ctx.ShouldBindJSON(&artifact); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := api.service.CreateWorkArtifact(id, artifact)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "submit_work_artifact", "intern:"+strconv.Itoa(int(id)), created.Title, ctx)
	ctx.JSON(http.StatusCreated, created)
}

func (api *API) reviewArtifact(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	artifact, err := api.service.GetArtifactForPermission(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanReviewArtifact(user, artifact.InternID) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var input service.ArtifactReviewInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := api.service.ReviewWorkArtifact(id, input)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "review_work_artifact", "artifact:"+strconv.Itoa(int(id)), updated.Status, ctx)
	ctx.JSON(http.StatusOK, updated)
}

func (api *API) mentorReviews(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	reviews, err := api.service.ListMentorReviews(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"reviews": reviews, "disclaimer": service.Disclaimer})
}

func (api *API) createMentorReview(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanCreateMentorReview(user, id) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var input service.MentorReviewInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	review, err := api.service.CreateMentorReview(id, user.ID, input)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "submit_mentor_review", "intern:"+strconv.Itoa(int(id)), review.RecommendationLevel, ctx)
	ctx.JSON(http.StatusCreated, review)
}

func (api *API) draftMentorReview(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanCreateMentorReview(user, id) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	draft, err := api.service.DraftMentorReview(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, draft)
}

func (api *API) hrReviews(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	reviews, err := api.service.ListHRReviews(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"reviews": reviews, "disclaimer": service.Disclaimer})
}

func (api *API) createHRReview(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanCreateHRReview(user) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var review model.HRReview
	if err := ctx.ShouldBindJSON(&review); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := api.service.CreateHRReview(id, user.ID, review)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "submit_hr_review", "intern:"+strconv.Itoa(int(id)), created.Status, ctx)
	ctx.JSON(http.StatusCreated, created)
}

func (api *API) listTalentPool(ctx *gin.Context) {
	result, err := api.service.ListTalentPool(ctx.Query("status"))
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"items": result, "disclaimer": service.Disclaimer})
}

func (api *API) talentPoolDetail(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	result, err := api.service.TalentPoolDetail(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (api *API) talentPoolDecision(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanDecideTalentPool(user) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var input service.TalentPoolDecisionInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := api.service.ApplyTalentPoolDecision(id, user.ID, input)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "talent_pool_decision", "intern:"+strconv.Itoa(int(id)), input.Action+"->"+result.Record.Status, ctx)
	ctx.JSON(http.StatusOK, result)
}

func (api *API) createCalibration(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	var session model.CalibrationSession
	if err := ctx.ShouldBindJSON(&session); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	created, err := api.service.CreateCalibrationSession(id, user.ID, session)
	if err != nil {
		writeError(ctx, err)
		return
	}
	api.recordAudit(user.ID, "create_calibration", "intern:"+strconv.Itoa(int(id)), created.Topic, ctx)
	ctx.JSON(http.StatusCreated, created)
}

func (api *API) listCalibrations(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	result, err := api.service.ListCalibrationSessions(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"sessions": result, "disclaimer": service.Disclaimer})
}

func (api *API) addCalibrationComment(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	session, err := api.service.GetCalibrationForPermission(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	user, _ := middleware.CurrentUser(ctx)
	if !api.permission.CanCommentCalibration(user, session.InternID) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	var payload struct {
		Comment string `json:"comment"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	comment, err := api.service.AddCalibrationComment(id, user.ID, user.Role, payload.Comment)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, comment)
}

func (api *API) completeCalibration(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	var payload struct {
		FinalTalentPoolStatus string `json:"finalTalentPoolStatus"`
		Summary               string `json:"summary"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	session, err := api.service.CompleteCalibration(id, payload.FinalTalentPoolStatus, payload.Summary)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, session)
}

func parseID(ctx *gin.Context, key string) (uint, bool) {
	raw := ctx.Param(key)
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return uint(value), true
}

func writeError(ctx *gin.Context, err error) {
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}
