package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"

	"gorm.io/gorm"
)

type AssessmentService struct {
	repo *repository.Repository
}

type RiskAssessment struct {
	RiskScore        int             `json:"riskScore"`
	RiskLevel        string          `json:"riskLevel"`
	RiskType         string          `json:"riskType"`
	Evidence         []string        `json:"evidence"`
	InterventionPlan string          `json:"interventionPlan"`
	Scorecard        ScorecardResult `json:"scorecard"`
}

type FitAssessment struct {
	FitScore           int             `json:"fitScore"`
	Dimensions         map[string]int  `json:"dimensions"`
	Evidence           []string        `json:"evidence"`
	AdvantageTags      []string        `json:"advantageTags"`
	RiskTags           []string        `json:"riskTags"`
	ConversionAdvice   string          `json:"conversionAdvice"`
	TalentPoolTag      string          `json:"talentPoolTag"`
	InterviewQuestions []string        `json:"interviewQuestions"`
	RiskPenalty        int             `json:"riskPenalty"`
	Scorecard          ScorecardResult `json:"scorecard"`
}

type ReportSignals struct {
	NeedSupport bool
	Positive    bool
	HelpWords   []string
	GoodWords   []string
}

type LatestReportSeverity struct {
	HasLatestReport   bool     `json:"hasLatestReport"`
	NeedSupport       bool     `json:"needSupport"`
	LowSelfScore      bool     `json:"lowSelfScore"`
	HasEmotionRisk    bool     `json:"hasEmotionRisk"`
	HasConfusionRisk  bool     `json:"hasConfusionRisk"`
	HasPositiveSignal bool     `json:"hasPositiveSignal"`
	Severity          string   `json:"severity"`
	Evidence          []string `json:"evidence"`
}

func NewAssessmentService(repo *repository.Repository) *AssessmentService {
	return &AssessmentService{repo: repo}
}

func (s *AssessmentService) RecalculateIntern(internID uint) error {
	intern, err := s.repo.GetIntern(internID)
	if err != nil {
		return err
	}

	reports, err := s.repo.ListWeeklyReports(internID)
	if err != nil {
		return err
	}
	feedbacks, err := s.repo.ListMentorFeedbacks(internID)
	if err != nil {
		return err
	}
	intervention, err := s.repo.GetInterventionByIntern(internID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if intern.ProgressBase == 0 {
		intern.ProgressBase = intern.Progress
	}
	if len(reports) > 0 {
		intern.SelfScore = reports[0].SelfScore
	}
	intern.Progress = adjustedProgress(intern, reports, feedbacks, intervention)
	scorecard := s.BuildScorecardAssessment(intern, reports, feedbacks, intervention)
	risk := riskAssessmentFromScorecard(scorecard, intern)
	intern.RiskLevel = risk.RiskLevel
	intern.RiskType = risk.RiskType
	intern.RiskEvidenceJSON = toJSON(risk.Evidence)
	intern.InterventionPlan = risk.InterventionPlan
	intern.FollowUpStatus = resolveFollowUpStatus(risk.RiskLevel, latestReportSeverity(reports, intern), reports, intervention)

	fit := fitAssessmentFromScorecard(scorecard)
	intern.Fit = fit.FitScore
	intern.FitEvidenceJSON = toJSON(fit.Evidence)
	intern.ConversionAdvice = fit.ConversionAdvice
	intern.TalentPoolTag = fit.TalentPoolTag
	intern.AdvantageTagsJSON = toJSON(fit.AdvantageTags)
	intern.RiskTagsJSON = toJSON(fit.RiskTags)
	intern.InterviewQuestions = toJSON(fit.InterviewQuestions)
	intern.SkillsJSON = toJSON(map[string]int{
		"任务完成":  fit.Dimensions["任务完成度"],
		"学习敏捷":  fit.Dimensions["学习敏捷度"],
		"沟通协作":  fit.Dimensions["沟通协作"],
		"业务理解":  fit.Dimensions["业务理解"],
		"AI 协作": fit.Dimensions["AI协作能力"],
		"成长潜力":  fit.FitScore,
	})

	if err := s.repo.UpdateIntern(&intern); err != nil {
		return err
	}

	if len(risk.Scorecard.Guardrails) > 0 {
		_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
			InternID:    internID,
			SourceType:  "system_assessment",
			EventType:   "risk_guardrail",
			SignalKey:   "scorecard_guardrail",
			Polarity:    "neutral",
			Confidence:  risk.Scorecard.ConfidenceScore,
			Reliability: 90,
			Content:     "Scorecard v4 触发保护线：" + strings.Join(risk.Scorecard.Guardrails, "；"),
			Weight:      18,
			OccurredAt:  time.Now(),
		})
	}

	if intervention.ID != 0 {
		intervention.RiskLevel = risk.RiskLevel
		intervention.Suggestion = risk.InterventionPlan
		intervention.Status = intern.FollowUpStatus
		intervention.NextCheckPoint = nextAssessmentCheckpoint(intern)
		if err := s.repo.SaveIntervention(&intervention); err != nil {
			return err
		}
	}

	return nil
}

func (s *AssessmentService) BuildRiskAssessment(intern model.Intern, weeklyReports []model.WeeklyReport, mentorFeedbacks []model.MentorFeedback, intervention model.Intervention) RiskAssessment {
	scorecard := s.BuildScorecardAssessment(intern, weeklyReports, mentorFeedbacks, intervention)
	evidence := scorecard.EvidenceSummary
	if len(evidence) == 0 {
		evidence = append(evidence, "暂无红橙触发信号，保持每周一次结构化反馈。")
	}

	return RiskAssessment{
		RiskScore:        scorecard.RiskScore,
		RiskLevel:        scorecard.RiskLevel,
		RiskType:         scorecard.RiskType,
		Evidence:         uniqueStrings(evidence),
		InterventionPlan: assessmentInterventionPlan(scorecard.RiskLevel, intern.Position),
		Scorecard:        scorecard,
	}
}

func (s *AssessmentService) BuildFitAssessment(intern model.Intern, weeklyReports []model.WeeklyReport, mentorFeedbacks []model.MentorFeedback) FitAssessment {
	scorecard := s.BuildScorecardAssessment(intern, weeklyReports, mentorFeedbacks, model.Intervention{})
	evidence := scorecardFitEvidence(scorecard)
	return FitAssessment{
		FitScore:           scorecard.FitScore,
		Dimensions:         scorecard.Dimensions,
		Evidence:           evidence,
		AdvantageTags:      scorecard.AdvantageTags,
		RiskTags:           scorecard.RiskTags,
		ConversionAdvice:   scorecard.ConversionAdvice,
		TalentPoolTag:      scorecard.TalentPoolTag,
		InterviewQuestions: scorecard.InterviewQuestions,
		RiskPenalty:        scorecard.RiskPenalty,
		Scorecard:          scorecard,
	}
}

func ExtractReportSignals(content string, summary WeeklySummary) ReportSignals {
	helpWords := matchedKeywords(content, []string{"不清楚", "不知道", "没方向", "迷茫", "希望导师", "希望", "不熟", "焦虑"})
	goodWords := matchedKeywords(content, []string{"主动", "复盘", "补充资料", "优化", "提前完成"})

	return ReportSignals{
		NeedSupport: summary.NeedSupport || len(helpWords) > 0,
		Positive:    len(goodWords) > 0,
		HelpWords:   helpWords,
		GoodWords:   goodWords,
	}
}

func latestReportSeverity(reports []model.WeeklyReport, intern model.Intern) LatestReportSeverity {
	if len(reports) == 0 {
		return LatestReportSeverity{Severity: "none"}
	}
	latest := reports[0]
	summary := parseWeeklySummary(latest)
	signals := ExtractReportSignals(latest.Content, summary)
	confusionWords := matchedKeywords(latest.Content, []string{"不清楚", "不知道", "没方向", "迷茫", "希望导师", "希望", "不熟"})
	emotionWords := matchedKeywords(latest.Content, []string{"焦虑", "担心", "压力", "跟不上", "沮丧"})
	needSupport := latest.NeedMentorSupport || signals.NeedSupport
	lowSelfScore := latest.SelfScore <= 5
	hasConfusion := len(confusionWords) > 0
	hasEmotion := len(emotionWords) > 0
	hasPositive := signals.Positive
	severity := "none"
	evidence := []string{}

	if needSupport || lowSelfScore || hasConfusion || hasEmotion {
		severity = "mild"
	}
	if needSupport && lowSelfScore && (hasConfusion || hasEmotion) {
		severity = "medium"
		evidence = append(evidence, "最新周报触发强风险信号保护线：同时出现导师支持需求、低自评分和迷茫 / 情绪信号，因此风险不被历史高分完全抵消。")
	}
	if severityAtLeast(severity, "medium") && (intern.Progress < 70 || intern.AIUsage < 65 || intern.FeedbackDays >= 7) {
		severity = "high"
		evidence = append(evidence, "强风险信号叠加任务完成率 / AI 协作 / 导师反馈节奏中的至少一项风险阈值，保护线提升至橙色观察。")
	}
	if intern.Progress < 60 && lowSelfScore && needSupport {
		severity = "critical"
		evidence = append(evidence, "任务完成率低于 60%，且最新周报低自评并请求导师支持，保护线提升至红色干预。")
	}
	if hasPositive {
		evidence = append(evidence, "最新周报也出现主动复盘、补充资料或优化信号，可作为缓解线索，但不会抵消 critical 级别风险。")
	}

	if hasConfusion {
		evidence = append(evidence, "最新周报迷茫 / 求助信号："+strings.Join(confusionWords, " / ")+"。")
	}
	if hasEmotion {
		evidence = append(evidence, "最新周报情绪风险信号："+strings.Join(emotionWords, " / ")+"。")
	}
	if lowSelfScore {
		evidence = append(evidence, "最新周报自评分 "+itoa(latest.SelfScore)+" 分，低于稳定区间。")
	}

	return LatestReportSeverity{
		HasLatestReport:   true,
		NeedSupport:       needSupport,
		LowSelfScore:      lowSelfScore,
		HasEmotionRisk:    hasEmotion,
		HasConfusionRisk:  hasConfusion,
		HasPositiveSignal: hasPositive,
		Severity:          severity,
		Evidence:          uniqueStrings(evidence),
	}
}

func isFreshStrongSeverity(severity LatestReportSeverity, reports []model.WeeklyReport, intervention model.Intervention) bool {
	if !severityAtLeast(severity.Severity, "medium") || len(reports) == 0 {
		return false
	}
	if intervention.ID == 0 {
		return true
	}
	if intervention.Status != "已沟通" && intervention.Status != "已缓解" {
		return true
	}
	return reports[0].CreatedAt.After(intervention.UpdatedAt)
}

func severityAtLeast(current, threshold string) bool {
	rank := map[string]int{"none": 0, "mild": 1, "medium": 2, "high": 3, "critical": 4}
	return rank[current] >= rank[threshold]
}

func adjustedProgress(intern model.Intern, reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention) int {
	progress := baseProgress(intern)
	if len(reports) > 0 {
		summary := parseWeeklySummary(reports[0])
		signals := ExtractReportSignals(reports[0].Content, summary)
		if signals.NeedSupport {
			progress -= 3
		}
		if signals.Positive {
			progress += 4
		}
		if reports[0].SelfScore <= 5 {
			progress -= 3
		}
		if reports[0].SelfScore >= 8 && !signals.NeedSupport {
			progress += 2
		}
	}
	confirmed := confirmedFeedbackCount(feedbacks)
	if confirmed > 0 {
		progress += minIntValue(confirmed*2, 6)
	}
	if intervention.Status == "已缓解" && !isFreshStrongSeverity(latestReportSeverity(reports, intern), reports, intervention) {
		progress += 2
	}
	return clampInt(progress, 35, 99)
}

func baseProgress(intern model.Intern) int {
	if intern.ProgressBase > 0 {
		return intern.ProgressBase
	}
	return intern.Progress
}

func taskLagRisk(progress int) int {
	if progress < 60 {
		return 95
	}
	if progress < 70 {
		return 70
	}
	if progress < 78 {
		return 45
	}
	if progress < 86 {
		return 20
	}
	return 8
}

func weeklySignalRisk(reports []model.WeeklyReport) (int, []string) {
	if len(reports) == 0 {
		return 35, []string{"近 7 天未提交周报，系统无法获得足够过程信号。"}
	}
	needCount := supportReportCount(reports)
	positiveCount := positiveReportCount(reports)
	latestSignals := ExtractReportSignals(reports[0].Content, parseWeeklySummary(reports[0]))
	evidence := []string{}
	if latestSignals.NeedSupport {
		evidence = append(evidence, "最近周报出现“"+strings.Join(latestSignals.HelpWords, " / ")+"”等迷茫或求助表达。")
	}
	if positiveCount > 0 {
		evidence = append(evidence, "周报出现主动复盘、补充资料或优化信号，可作为风险缓解依据。")
	}
	if needCount >= 2 {
		return 92, evidence
	}
	if needCount == 1 {
		return 78, evidence
	}
	if positiveCount > 0 {
		return 10, evidence
	}
	return 22, evidence
}

func feedbackGapRisk(intern model.Intern, feedbacks []model.MentorFeedback) (int, string) {
	if confirmedFeedbackCount(feedbacks) > 0 {
		return 10, "已有导师确认反馈，反馈缺口风险下降，但仍需观察执行效果。"
	}
	if intern.FeedbackDays >= 10 {
		return 90, "导师反馈间隔 " + itoa(intern.FeedbackDays) + " 天，超过建议节奏，存在带教缺口。"
	}
	if intern.FeedbackDays >= 7 {
		return 68, "导师反馈间隔 " + itoa(intern.FeedbackDays) + " 天，接近风险阈值。"
	}
	if intern.FeedbackDays >= 4 {
		return 35, "导师反馈间隔 " + itoa(intern.FeedbackDays) + " 天，建议保持结构化反馈节奏。"
	}
	return 10, ""
}

func aiUsageRisk(aiUsage int) int {
	if aiUsage < 55 {
		return 82
	}
	if aiUsage < 70 {
		return 48
	}
	return 10
}

func selfScoreRisk(intern model.Intern, reports []model.WeeklyReport) (int, string) {
	score := intern.SelfScore
	if len(reports) > 0 {
		score = reports[0].SelfScore
	}
	if score <= 5 {
		return 82, "自评分 " + itoa(score) + " 分，低于稳定区间，可能存在信心不足或任务卡点。"
	}
	if score >= 9 && intern.Progress < 70 {
		return 60, "自评分 " + itoa(score) + " 分但完成率偏低，存在自评与过程数据不一致。"
	}
	return 10, ""
}

func riskLevelFromScore(score int) string {
	if score >= 70 {
		return "红色"
	}
	if score >= 50 {
		return "橙色"
	}
	if score >= 30 {
		return "黄色"
	}
	return "绿色"
}

func riskTypeFromSignals(taskRisk, weeklyRisk, feedbackRisk, aiRisk int) string {
	if taskRisk >= 60 {
		return "进度滞后"
	}
	if weeklyRisk >= 70 {
		return "角色迷茫"
	}
	if feedbackRisk >= 65 {
		return "反馈缺失"
	}
	if aiRisk >= 45 {
		return "AI 协作不足"
	}
	return "正常成长"
}

func resolveFollowUpStatus(riskLevel string, severity LatestReportSeverity, reports []model.WeeklyReport, intervention model.Intervention) string {
	if isFreshStrongSeverity(severity, reports, intervention) {
		return "待跟进"
	}
	if intervention.Status == "已缓解" || intervention.Status == "已沟通" || intervention.Status == "待跟进" {
		return intervention.Status
	}
	if riskLevel == "绿色" {
		return "已缓解"
	}
	if riskLevel == "黄色" {
		return "已沟通"
	}
	return "待跟进"
}

func parseWeeklySummary(report model.WeeklyReport) WeeklySummary {
	var summary WeeklySummary
	if report.AISummaryJSON == "" {
		return summary
	}
	_ = json.Unmarshal([]byte(report.AISummaryJSON), &summary)
	return summary
}

func supportReportCount(reports []model.WeeklyReport) int {
	count := 0
	for _, report := range reports {
		if ExtractReportSignals(report.Content, parseWeeklySummary(report)).NeedSupport || report.NeedMentorSupport {
			count++
		}
	}
	return count
}

func positiveReportCount(reports []model.WeeklyReport) int {
	count := 0
	for _, report := range reports {
		if ExtractReportSignals(report.Content, parseWeeklySummary(report)).Positive {
			count++
		}
	}
	return count
}

func confirmedFeedbackCount(feedbacks []model.MentorFeedback) int {
	count := 0
	for _, feedback := range feedbacks {
		if feedback.Confirmed {
			count++
		}
	}
	return count
}

func aiContentBonus(reports []model.WeeklyReport) int {
	for _, report := range reports {
		if strings.Contains(strings.ToLower(report.Content), "ai") || strings.Contains(report.Content, "智能") {
			return 5
		}
	}
	return 0
}

func fitRiskPenalty(riskLevel string) int {
	switch riskLevel {
	case "红色":
		return 15
	case "橙色":
		return 8
	case "黄色":
		return 3
	default:
		return 0
	}
}

func fitFreshnessPenalty(severity string) int {
	switch severity {
	case "critical":
		return 10
	case "high":
		return 6
	case "medium":
		return 3
	default:
		return 0
	}
}

func fitConversionAdvice(fitScore int, riskLevel string) string {
	if fitScore >= 88 && riskLevel != "红色" && riskLevel != "橙色" {
		return "强推荐"
	}
	if fitScore < 66 || riskLevel == "红色" {
		return "需重点干预"
	}
	return "继续观察"
}

func fitTalentPoolTag(advice string) string {
	if advice == "强推荐" {
		return "进入人才池"
	}
	if advice == "需重点干预" {
		return "暂不推荐"
	}
	return "继续观察"
}

func fitAdvantageTags(dimensions map[string]int, advice string, confirmedCount int) []string {
	tags := []string{}
	if dimensions["任务完成度"] >= 82 {
		tags = append(tags, "交付稳定")
	}
	if dimensions["学习敏捷度"] >= 80 {
		tags = append(tags, "学习敏捷")
	}
	if dimensions["AI协作能力"] >= 80 {
		tags = append(tags, "AI 协作成熟")
	}
	if confirmedCount > 0 {
		tags = append(tags, "能吸收导师反馈")
	}
	if advice == "强推荐" {
		tags = append(tags, "可进入人才池")
	}
	if len(tags) == 0 {
		tags = append(tags, "有成长信号")
	}
	return uniqueStrings(tags)
}

func fitRiskTags(riskLevel string, dimensions map[string]int, supportCount int) []string {
	if riskLevel == "绿色" && supportCount == 0 {
		return []string{"低风险", "节奏稳定"}
	}
	tags := []string{}
	if riskLevel == "红色" || riskLevel == "橙色" {
		tags = append(tags, "需跟进")
	}
	if dimensions["任务完成度"] < 70 {
		tags = append(tags, "交付节奏")
	}
	if dimensions["沟通协作"] < 70 {
		tags = append(tags, "沟通协作")
	}
	if dimensions["AI协作能力"] < 70 {
		tags = append(tags, "工具使用")
	}
	if supportCount > 0 {
		tags = append(tags, "目标迷茫")
	}
	if len(tags) == 0 {
		tags = append(tags, "继续观察")
	}
	return uniqueStrings(tags)
}

func assessmentInterventionPlan(riskLevel, position string) string {
	focus := map[string]string{
		"研发": "用一个真实模块重排任务边界，提供代码评审样例。",
		"产品": "用一个真实需求拆解目标用户、指标和交付标准。",
		"销售": "用一个真实客户案例演练客户分层和下一步跟进。",
	}[position]
	if riskLevel == "红色" {
		return "HR 24 小时内约 30 分钟澄清会，导师同步降低任务粒度；" + focus
	}
	if riskLevel == "橙色" {
		return "导师本周安排一对一，确认任务优先级和交付样例；" + focus
	}
	if riskLevel == "黄色" {
		return "保持周反馈节奏，要求实习生提交一次结构化复盘；" + focus
	}
	return "保持常规带教节奏，增加可独立承担的小任务，沉淀为过程证据。"
}

func assessmentInterviewQuestions(position, riskLevel string) []string {
	base := map[string][]string{
		"研发": {"请讲一个你最近处理的服务边界问题。", "如果代码评审意见互相冲突，你会如何推进？"},
		"产品": {"请讲一个你把用户问题转成产品需求的例子。", "如果业务方只给结论不给数据，你会如何追问？"},
		"销售": {"请讲一个你判断客户阶段的例子。", "如果客户反复提出价格异议，你会如何处理？"},
	}[position]
	riskQuestion := "你希望 90 天后独立承担哪类任务？"
	if riskLevel != "绿色" {
		riskQuestion = "你最近最卡的一件事是什么，已经尝试过哪些解决方式？"
	}
	return append(base, riskQuestion)
}

func nextAssessmentCheckpoint(intern model.Intern) string {
	plan := parsePhasePlan(intern.PhasePlanJSON)
	if len(plan) > 0 {
		return "下周复盘时检查：" + plan[0].EvaluationStandard
	}
	return "确认 " + intern.Position + " 岗本周唯一优先交付物。"
}

func matchedKeywords(content string, keywords []string) []string {
	result := []string{}
	lowerContent := strings.ToLower(content)
	for _, keyword := range keywords {
		if strings.Contains(lowerContent, strings.ToLower(keyword)) {
			result = append(result, keyword)
		}
	}
	return uniqueStrings(result)
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func minIntValue(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxIntValue(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func uniqueStrings(items []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}
