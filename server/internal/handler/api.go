package handler

import (
	"net/http"
	"strconv"

	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

type API struct {
	service *service.AppService
}

func New(service *service.AppService) *API {
	return &API{service: service}
}

func (api *API) Register(router *gin.Engine) {
	group := router.Group("/api")
	group.GET("/health", api.health)
	group.GET("/bootstrap", api.bootstrap)
	group.GET("/interns", api.listInterns)
	group.GET("/interns/:id", api.getIntern)
	group.GET("/interns/:id/growth-path", api.growthPath)
	group.GET("/interns/:id/evidence", api.evidence)
	group.GET("/interns/:id/fit-analysis", api.fitAnalysis)
	group.POST("/interns/:id/fit-analysis/regenerate", api.fitAnalysis)
	group.GET("/dashboard/hr", api.hrDashboard)
	group.GET("/dashboard/recruiter", api.recruiterDashboard)
	group.POST("/weekly-reports", api.submitWeeklyReport)
	group.POST("/weekly-reports/:id/ai-summary", api.regenerateWeeklySummary)
	group.GET("/interns/:id/weekly-reports", api.weeklyReports)
	group.POST("/mentor-feedbacks/draft", api.mentorFeedbackDraft)
	group.POST("/mentor-feedbacks", api.mentorFeedbackDraft)
	group.PATCH("/mentor-feedbacks/:id/confirm", api.confirmMentorFeedback)
	group.GET("/interns/:id/mentor-feedbacks", api.mentorFeedbacks)
	group.PATCH("/interventions/:id/status", api.updateInterventionStatus)
	group.POST("/interventions/:id/generate", api.generateIntervention)
}

func (api *API) health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "intern-energy-station-api",
		"version": "1.0.0",
	})
}

func (api *API) bootstrap(ctx *gin.Context) {
	interns, err := api.service.ListInterns("", "")
	if err != nil {
		writeError(ctx, err)
		return
	}
	dashboard, err := api.service.HRDashboard()
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"interns":     interns,
		"hrDashboard": dashboard,
		"disclaimer":  service.Disclaimer,
	})
}

func (api *API) listInterns(ctx *gin.Context) {
	interns, err := api.service.ListInterns(ctx.Query("position"), ctx.Query("riskLevel"))
	if err != nil {
		writeError(ctx, err)
		return
	}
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
	interns, err := api.service.ListInterns("", "")
	if err != nil {
		writeError(ctx, err)
		return
	}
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
	report, summary, err := api.service.SubmitWeeklyReport(request.InternID, request.Week, request.Content, request.SelfScore)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"id":         report.ID,
		"internId":   report.InternID,
		"aiSummary":  summary,
		"disclaimer": service.Disclaimer,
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
	feedback, template, err := api.service.CreateMentorFeedbackDraft(request.InternID, request.MentorName, request.Observation)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{
		"id":                feedback.ID,
		"internId":          feedback.InternID,
		"aiDraft":           feedback.AIDraft,
		"threePartFeedback": template,
		"confirmed":         feedback.Confirmed,
		"disclaimer":        service.Disclaimer,
	})
}

func (api *API) confirmMentorFeedback(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	feedback, err := api.service.ConfirmMentorFeedback(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"id":         feedback.ID,
		"internId":   feedback.InternID,
		"confirmed":  feedback.Confirmed,
		"status":     "已同步至 HR 看板 / 已记录为过程证据",
		"disclaimer": service.Disclaimer,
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
	intervention, err := api.service.UpdateInterventionStatus(id, request.Status)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"internId":       intervention.InternID,
		"status":         intervention.Status,
		"owner":          intervention.Owner,
		"nextCheckPoint": intervention.NextCheckPoint,
		"disclaimer":     service.Disclaimer,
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

func (api *API) fitAnalysis(ctx *gin.Context) {
	id, ok := parseID(ctx, "id")
	if !ok {
		return
	}
	analysis, err := api.service.FitAnalysis(id)
	if err != nil {
		writeError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, analysis)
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
