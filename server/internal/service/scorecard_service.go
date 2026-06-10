package service

import (
	"math"
	"strings"
	"time"

	"intern-energy-station/server/internal/model"
)

type ScorecardCheck struct {
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Category        string   `json:"category"`
	Weight          int      `json:"weight"`
	RawScore        int      `json:"rawScore"`
	NormalizedScore int      `json:"normalizedScore"`
	WeightedScore   float64  `json:"weightedScore"`
	Level           string   `json:"level"`
	Evidence        []string `json:"evidence"`
	DataSources     []string `json:"dataSources"`
	Confidence      int      `json:"confidence"`
}

type ScorecardResult struct {
	RiskScore          int              `json:"riskScore"`
	RiskLevel          string           `json:"riskLevel"`
	RiskType           string           `json:"riskType"`
	RiskChecks         []ScorecardCheck `json:"riskChecks"`
	FitScore           int              `json:"fitScore"`
	FitLevel           string           `json:"fitLevel"`
	FitChecks          []ScorecardCheck `json:"fitChecks"`
	Dimensions         map[string]int   `json:"dimensions"`
	ConfidenceScore    int              `json:"confidenceScore"`
	ConfidenceLevel    string           `json:"confidenceLevel"`
	ConfidenceChecks   []ScorecardCheck `json:"confidenceChecks"`
	RiskPenalty        int              `json:"riskPenalty"`
	Guardrails         []string         `json:"guardrails"`
	CalibrationNotes   []string         `json:"calibrationNotes"`
	EvidenceSummary    []string         `json:"evidenceSummary"`
	ConversionAdvice   string           `json:"conversionAdvice"`
	TalentPoolTag      string           `json:"talentPoolTag"`
	AdvantageTags      []string         `json:"advantageTags"`
	RiskTags           []string         `json:"riskTags"`
	InterviewQuestions []string         `json:"interviewQuestions"`
	Disclaimer         string           `json:"disclaimer"`
}

func (s *AssessmentService) BuildScorecardAssessment(intern model.Intern, weeklyReports []model.WeeklyReport, mentorFeedbacks []model.MentorFeedback, intervention model.Intervention) ScorecardResult {
	latestSeverity := latestReportSeverity(weeklyReports, intern)
	freshStrongRisk := isFreshStrongSeverity(latestSeverity, weeklyReports, intervention)
	confidenceChecks := buildConfidenceChecks(intern, weeklyReports, mentorFeedbacks, intervention)
	confidenceScore := weightedCheckScore(confidenceChecks)
	confidenceLevel := confidenceLevelFromScore(confidenceScore)

	riskChecks := buildRiskChecks(intern, weeklyReports, mentorFeedbacks, intervention, latestSeverity)
	riskScore := weightedCheckScore(riskChecks)
	guardrails := []string{}
	calibrationNotes := []string{
		"Scorecard v4 使用多检查项 Rubric 评分，每项都有权重、证据和置信度。",
		"LLM 只负责信号抽取和解释，风险等级、适岗分和人才池标签由确定性规则引擎计算。",
	}
	if freshStrongRisk {
		switch latestSeverity.Severity {
		case "medium":
			if riskScore < 30 {
				riskScore = 30
			}
			guardrails = append(guardrails, "迷茫 + 低自评 + 求助触发最近强风险信号保护线，风险至少为黄色。")
		case "high":
			if riskScore < 50 {
				riskScore = 50
			}
			guardrails = append(guardrails, "强风险信号叠加任务 / AI 协作 / 导师反馈风险，风险至少为橙色。")
		case "critical":
			if riskScore < 70 {
				riskScore = 70
			}
			guardrails = append(guardrails, "完成率 < 60 + 低自评 + 求助触发红色保护线。")
		}
	}
	if confidenceScore < 60 {
		if riskScore < 30 {
			riskScore = 30
		}
		guardrails = append(guardrails, "过程证据不足，系统不做低风险确定判断。")
	}
	if freshStrongRisk && intervention.ID != 0 && (intervention.Status == "已沟通" || intervention.Status == "已缓解") {
		guardrails = append(guardrails, "最新风险晚于已缓解记录，系统重新打开观察。")
	}
	riskScore = clampInt(riskScore, 0, 100)
	riskLevel := riskLevelFromScore(riskScore)
	riskType := scorecardRiskType(riskChecks)
	if confidenceScore < 60 {
		riskType = "信息不足"
	}

	fitChecks := buildFitChecks(intern, weeklyReports, mentorFeedbacks, intervention)
	fitBaseScore := weightedCheckScore(fitChecks)
	riskPenalty := scorecardRiskPenalty(riskLevel, latestSeverity.Severity)
	riskPenalty = adjustedRiskPenalty(riskPenalty, riskLevel, weeklyReports, mentorFeedbacks, intervention, latestSeverity)
	fitScore := clampInt(fitBaseScore-riskPenalty, 0, 100)
	dimensions := dimensionsFromFitChecks(fitChecks)
	conversionAdvice := fitConversionAdvice(fitScore, riskLevel)
	talentPoolTag := fitTalentPoolTag(conversionAdvice)
	if confidenceScore < 60 {
		if conversionAdvice == "强推荐" {
			conversionAdvice = "继续观察"
		}
		if talentPoolTag == "进入人才池" {
			talentPoolTag = "继续观察"
		}
	}
	supportCount := supportReportCount(weeklyReports)
	confirmedCount := confirmedFeedbackCount(mentorFeedbacks)
	evidenceSummary := scorecardEvidenceSummary(riskChecks, fitChecks, confidenceChecks, guardrails)

	return ScorecardResult{
		RiskScore:          riskScore,
		RiskLevel:          riskLevel,
		RiskType:           riskType,
		RiskChecks:         riskChecks,
		FitScore:           fitScore,
		FitLevel:           fitLevelFromScore(fitScore),
		FitChecks:          fitChecks,
		Dimensions:         dimensions,
		ConfidenceScore:    confidenceScore,
		ConfidenceLevel:    confidenceLevel,
		ConfidenceChecks:   confidenceChecks,
		RiskPenalty:        riskPenalty,
		Guardrails:         uniqueStrings(guardrails),
		CalibrationNotes:   calibrationNotes,
		EvidenceSummary:    evidenceSummary,
		ConversionAdvice:   conversionAdvice,
		TalentPoolTag:      talentPoolTag,
		AdvantageTags:      fitAdvantageTags(dimensions, conversionAdvice, confirmedCount),
		RiskTags:           fitRiskTags(riskLevel, dimensions, supportCount),
		InterviewQuestions: assessmentInterviewQuestions(intern.Position, riskLevel),
		Disclaimer:         Disclaimer,
	}
}

func buildRiskChecks(intern model.Intern, reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention, severity LatestReportSeverity) []ScorecardCheck {
	return []ScorecardCheck{
		taskDeliveryRiskCheck(intern),
		weeklyNarrativeRiskCheck(reports),
		selfConsistencyRiskCheck(intern, reports),
		mentorFeedbackGapRiskCheck(intern, feedbacks),
		aiWorkflowRiskCheck(intern, reports),
		communicationCollaborationRiskCheck(reports, feedbacks),
		trendDeteriorationRiskCheck(reports, intervention, severity),
	}
}

func taskDeliveryRiskCheck(intern model.Intern) ScorecardCheck {
	raw := 1
	switch {
	case intern.Progress >= 90:
		raw = 1
	case intern.Progress >= 80:
		raw = 2
	case intern.Progress >= 70:
		raw = 4
	case intern.Progress >= 60:
		raw = 7
	default:
		raw = 10
	}
	return makeScorecardCheck("task_delivery_risk", "任务交付风险", "risk", 22, raw, []string{
		"任务完成率 " + itoa(intern.Progress) + "%，阶段为“" + intern.Stage + "”，岗位为“" + intern.Position + "”。",
	}, []string{"task"}, 92)
}

func weeklyNarrativeRiskCheck(reports []model.WeeklyReport) ScorecardCheck {
	if len(reports) == 0 {
		return makeScorecardCheck("weekly_narrative_risk", "周报叙事风险", "risk", 20, 6, []string{
			"暂无周报，系统缺少迷茫、求助和主动复盘等过程信号。",
		}, []string{"weekly_report"}, 35)
	}
	latest := reports[0]
	summary := parseWeeklySummary(latest)
	signals := ExtractReportSignals(latest.Content, summary)
	confusion := matchedKeywords(latest.Content, []string{"不清楚", "不知道", "没方向", "迷茫", "希望导师", "焦虑"})
	raw := 2
	evidence := []string{"最新周报：“" + trimForEvidence(latest.Content) + "”。"}
	if len(confusion) > 0 {
		raw = maxIntValue(raw, 7)
		evidence = append(evidence, "周报出现迷茫 / 情绪 / 求助信号："+strings.Join(confusion, " / ")+"。")
	}
	if (latest.NeedMentorSupport || signals.NeedSupport) && latest.SelfScore <= 5 {
		raw = maxIntValue(raw, 8)
		evidence = append(evidence, "needsMentorSupport=true 且自评分 "+itoa(latest.SelfScore)+"，周报叙事风险提升。")
	}
	if signals.Positive {
		raw = maxIntValue(2, raw-2)
		evidence = append(evidence, "周报出现主动复盘 / 补充资料 / 优化信号，风险下调但不抵消强保护线。")
	}
	return makeScorecardCheck("weekly_narrative_risk", "周报叙事风险", "risk", 20, raw, evidence, []string{"weekly_report", "ai_trace"}, 86)
}

func selfConsistencyRiskCheck(intern model.Intern, reports []model.WeeklyReport) ScorecardCheck {
	score := intern.SelfScore
	if len(reports) > 0 {
		score = reports[0].SelfScore
	}
	raw := 2
	evidence := []string{"自评分 " + itoa(score) + "，任务完成率 " + itoa(intern.Progress) + "%。"}
	if score <= 5 {
		raw = 8
		evidence = append(evidence, "低自评可能意味着信心不足、任务卡点或角色理解不足。")
	} else if score >= 9 && intern.Progress < 70 {
		raw = 7
		evidence = append(evidence, "自评分很高但完成率低于 70%，存在自评与过程数据不一致。")
	} else if score <= 8 {
		raw = 4
	}
	return makeScorecardCheck("self_consistency_risk", "自评一致性风险", "risk", 12, raw, evidence, []string{"task", "weekly_report"}, 82)
}

func mentorFeedbackGapRiskCheck(intern model.Intern, feedbacks []model.MentorFeedback) ScorecardCheck {
	raw := 2
	evidence := []string{"导师反馈间隔 " + itoa(intern.FeedbackDays) + " 天。"}
	if confirmedFeedbackCount(feedbacks) > 0 {
		raw = 2
		evidence = append(evidence, "已有导师确认反馈，反馈缺口风险下降。")
	} else if intern.FeedbackDays >= 10 {
		raw = 9
		evidence = append(evidence, "反馈间隔 >=10 天，带教节奏明显缺口。")
	} else if intern.FeedbackDays >= 7 {
		raw = 7
		evidence = append(evidence, "反馈间隔 >=7 天，达到风险阈值。")
	} else if intern.FeedbackDays >= 4 {
		raw = 4
	}
	return makeScorecardCheck("mentor_feedback_gap_risk", "导师反馈缺口", "risk", 14, raw, evidence, []string{"mentor_feedback"}, 78)
}

func aiWorkflowRiskCheck(intern model.Intern, reports []model.WeeklyReport) ScorecardCheck {
	raw := 1
	switch {
	case intern.AIUsage >= 80:
		raw = 1
	case intern.AIUsage >= 65:
		raw = 3
	case intern.AIUsage >= 50:
		raw = 6
	default:
		raw = 8
	}
	evidence := []string{"AI 协作使用率 " + itoa(intern.AIUsage) + "%。"}
	if containsAny(allReportContent(reports), []string{"AI", "ai", "智能", "prompt", "复盘", "工具辅助"}) {
		raw = maxIntValue(1, raw-1)
		evidence = append(evidence, "周报体现 AI / 工具 / 复盘工作流，AI 协作风险下调。")
	}
	return makeScorecardCheck("ai_workflow_risk", "AI 协作不足", "risk", 10, raw, evidence, []string{"task", "weekly_report"}, 76)
}

func communicationCollaborationRiskCheck(reports []model.WeeklyReport, feedbacks []model.MentorFeedback) ScorecardCheck {
	content := allReportContent(reports)
	feedbackContent := allFeedbackContent(feedbacks)
	raw := 2
	evidence := []string{"扫描周报和导师反馈中的表达、会议、需求澄清和协作信号。"}
	if containsAny(content, []string{"不敢问", "沟通少", "表达少", "会议不发言", "不知道找谁", "会议表达偏少"}) {
		raw = maxIntValue(raw, 8)
		evidence = append(evidence, "周报出现沟通协作风险表达。")
	}
	if containsAny(feedbackContent, []string{"表达少", "沟通不足", "不主动", "会议表达偏少"}) {
		raw = maxIntValue(raw, 7)
		evidence = append(evidence, "导师反馈提到表达或沟通不足。")
	}
	if confirmedFeedbackCount(feedbacks) > 0 && containsAny(feedbackContent, []string{"下周", "提交", "完成", "确认"}) {
		raw = maxIntValue(1, raw-2)
		evidence = append(evidence, "导师确认反馈且包含明确下一步动作，沟通协作风险下调。")
	}
	return makeScorecardCheck("communication_collaboration_risk", "沟通协作风险", "risk", 10, raw, evidence, []string{"weekly_report", "mentor_feedback"}, 72)
}

func trendDeteriorationRiskCheck(reports []model.WeeklyReport, intervention model.Intervention, severity LatestReportSeverity) ScorecardCheck {
	raw := 2
	evidence := []string{"比较最近两次周报、自评分变化和 HR 干预时间。"}
	if len(reports) >= 2 && reports[1].SelfScore-reports[0].SelfScore >= 2 {
		raw = maxIntValue(raw, 8)
		evidence = append(evidence, "最新自评分较上一周下降 "+itoa(reports[1].SelfScore-reports[0].SelfScore)+" 分。")
	}
	if len(reports) >= 2 {
		latestSignals := ExtractReportSignals(reports[0].Content, parseWeeklySummary(reports[0]))
		previousSignals := ExtractReportSignals(reports[1].Content, parseWeeklySummary(reports[1]))
		if latestSignals.NeedSupport && previousSignals.Positive {
			raw = maxIntValue(raw, 7)
			evidence = append(evidence, "周报趋势从主动复盘转为迷茫 / 求助。")
		}
	}
	if len(reports) > 0 && intervention.ID != 0 && intervention.Status == "已缓解" && reports[0].CreatedAt.After(intervention.UpdatedAt) && severityAtLeast(severity.Severity, "medium") {
		raw = maxIntValue(raw, 8)
		evidence = append(evidence, "HR 已缓解后又出现新的 medium 以上风险信号。")
	}
	return makeScorecardCheck("trend_deterioration_risk", "趋势恶化风险", "risk", 12, raw, evidence, []string{"weekly_report", "intervention"}, 70)
}

func buildFitChecks(intern model.Intern, reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention) []ScorecardCheck {
	return []ScorecardCheck{
		deliveryFitCheck(intern),
		learningAgilityFitCheck(intern, reports, feedbacks),
		communicationFitCheck(reports, feedbacks),
		businessUnderstandingFitCheck(intern, reports),
		aiCollaborationFitCheck(intern, reports),
		feedbackAbsorptionFitCheck(reports, feedbacks, intervention),
	}
}

func deliveryFitCheck(intern model.Intern) ScorecardCheck {
	raw := score10FromProgress(intern.Progress)
	return makeScorecardCheck("delivery_fit", "任务完成度", "fit", 22, raw, []string{
		"任务完成率 " + itoa(intern.Progress) + "%，对应阶段为“" + intern.Stage + "”。",
	}, []string{"task"}, 92)
}

func learningAgilityFitCheck(intern model.Intern, reports []model.WeeklyReport, feedbacks []model.MentorFeedback) ScorecardCheck {
	positive := positiveReportCount(reports)
	support := supportReportCount(reports)
	confirmed := confirmedFeedbackCount(feedbacks)
	skills := parseMapInt(intern.SkillsJSON)
	raw := clampInt((skills["学习敏捷"]+5)/10+positive*2+confirmed-support, 1, 10)
	evidence := []string{"结合主动复盘、补充资料、优化信号和导师确认反馈。"}
	if positive > 0 {
		evidence = append(evidence, "周报出现主动复盘 / 补充资料 / 优化信号。")
	}
	if confirmed > 0 {
		evidence = append(evidence, "已有导师确认反馈，可观察反馈吸收。")
	}
	return makeScorecardCheck("learning_agility_fit", "学习敏捷度", "fit", 18, raw, evidence, []string{"weekly_report", "mentor_feedback"}, 78)
}

func communicationFitCheck(reports []model.WeeklyReport, feedbacks []model.MentorFeedback) ScorecardCheck {
	raw := 7
	content := allReportContent(reports) + " " + allFeedbackContent(feedbacks)
	evidence := []string{"观察是否主动澄清问题、表达是否具体、是否有会议协作证据。"}
	if containsAny(content, []string{"表达少", "沟通不足", "会议不发言", "不敢问", "不知道找谁"}) {
		raw -= 3
		evidence = append(evidence, "过程证据出现表达或沟通不足。")
	}
	if containsAny(content, []string{"具体问题", "确认", "澄清", "同步", "主动问"}) {
		raw += 1
		evidence = append(evidence, "过程证据出现具体问题或主动澄清行为。")
	}
	if supportReportCount(reports) > 0 && !containsAny(content, []string{"具体", "目标", "优先级", "交付标准"}) {
		raw -= 1
		evidence = append(evidence, "只表达迷茫但缺少具体卡点，沟通维度保守评分。")
	}
	return makeScorecardCheck("communication_fit", "沟通协作", "fit", 16, clampInt(raw, 1, 10), evidence, []string{"weekly_report", "mentor_feedback"}, 72)
}

func businessUnderstandingFitCheck(intern model.Intern, reports []model.WeeklyReport) ScorecardCheck {
	content := allReportContent(reports) + " " + intern.WeeklyLog
	raw := 5 + score10FromProgress(intern.Progress)/3
	positionKeywords := map[string][]string{
		"产品": {"用户", "指标", "需求", "业务目标", "流程", "竞品"},
		"研发": {"模块", "代码", "稳定性", "接口", "异常", "服务"},
		"销售": {"客户", "线索", "转化", "跟进", "商机", "异议"},
	}[intern.Position]
	evidence := []string{"判断是否能把岗位任务连接到业务目标。"}
	if containsAny(content, positionKeywords) {
		raw += 2
		evidence = append(evidence, "周报 / 任务中出现岗位业务关键词："+strings.Join(matchedKeywords(content, positionKeywords), " / ")+"。")
	}
	if supportReportCount(reports) > 0 && !containsAny(content, positionKeywords) {
		raw -= 2
		evidence = append(evidence, "有求助信号但缺少岗位业务目标表达。")
	}
	return makeScorecardCheck("business_understanding_fit", "业务理解", "fit", 16, clampInt(raw, 1, 10), evidence, []string{"task", "weekly_report"}, 74)
}

func aiCollaborationFitCheck(intern model.Intern, reports []model.WeeklyReport) ScorecardCheck {
	raw := score10FromPercent(intern.AIUsage)
	evidence := []string{"AI 协作使用率 " + itoa(intern.AIUsage) + "%。"}
	if containsAny(allReportContent(reports), []string{"AI", "ai", "智能", "prompt", "工具", "辅助", "代码辅助", "客户分析", "需求拆解"}) {
		raw = minIntValue(10, raw+1)
		evidence = append(evidence, "周报体现 AI 辅助检索、复盘、需求拆解、代码辅助或客户分析。")
	}
	return makeScorecardCheck("ai_collaboration_fit", "AI 协作能力", "fit", 12, raw, evidence, []string{"task", "weekly_report", "ai_trace"}, 76)
}

func feedbackAbsorptionFitCheck(reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention) ScorecardCheck {
	confirmed := confirmedFeedbackCount(feedbacks)
	raw := 4 + confirmed*2
	evidence := []string{"结合导师确认反馈、HR 跟进状态和后续行动证据。"}
	if confirmed > 0 {
		evidence = append(evidence, "导师确认反馈数量 "+itoa(confirmed)+"，说明反馈已沉淀为过程证据。")
	}
	if intervention.Status == "已沟通" || intervention.Status == "已缓解" {
		raw += 1
		evidence = append(evidence, "HR 跟进状态为“"+intervention.Status+"”。")
	}
	if positiveReportCount(reports) > 0 {
		raw += 1
		evidence = append(evidence, "周报出现主动复盘 / 优化，作为吸收反馈后的行动信号。")
	}
	return makeScorecardCheck("feedback_absorption_fit", "反馈吸收情况", "fit", 16, clampInt(raw, 1, 10), evidence, []string{"mentor_feedback", "intervention", "weekly_report"}, 72)
}

func buildConfidenceChecks(intern model.Intern, reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention) []ScorecardCheck {
	phasePlan := parsePhasePlan(intern.PhasePlanJSON)
	taskRaw := 7
	if intern.Progress > 0 && intern.Stage != "" && len(phasePlan) > 0 {
		taskRaw = 10
	}
	weeklyRaw := 2
	if len(reports) > 0 {
		weeklyRaw = 8
		if !reports[0].CreatedAt.IsZero() && time.Since(reports[0].CreatedAt) <= 7*24*time.Hour {
			weeklyRaw = 10
		}
	}
	mentorRaw := 2
	if len(feedbacks) > 0 {
		mentorRaw = 5
	}
	if confirmedFeedbackCount(feedbacks) > 0 {
		mentorRaw = 10
	}
	interventionRaw := 3
	if intervention.ID != 0 && intervention.Status != "" {
		interventionRaw = 9
	}
	aiRaw := 1
	if len(reports) > 0 {
		aiRaw = 8
	}
	if len(reports) > 0 && reports[0].AISummaryJSON != "" {
		aiRaw = 9
	}

	return []ScorecardCheck{
		makeScorecardCheck("task_data_coverage", "任务数据覆盖度", "confidence", 25, taskRaw, []string{"存在 progress、stage 和 30/60/90 phasePlan。"}, []string{"task"}, 95),
		makeScorecardCheck("weekly_report_coverage", "周报数据覆盖度", "confidence", 25, weeklyRaw, []string{"周报数量 " + itoa(len(reports)) + "。"}, []string{"weekly_report"}, 90),
		makeScorecardCheck("mentor_feedback_coverage", "导师反馈覆盖度", "confidence", 20, mentorRaw, []string{"导师反馈数量 " + itoa(len(feedbacks)) + "，已确认 " + itoa(confirmedFeedbackCount(feedbacks)) + "。"}, []string{"mentor_feedback"}, 86),
		makeScorecardCheck("intervention_coverage", "HR 干预覆盖度", "confidence", 15, interventionRaw, []string{"HR 跟进状态：“" + emptyFallback(intervention.Status, "暂无") + "”。"}, []string{"intervention"}, 82),
		makeScorecardCheck("ai_trace_coverage", "AITrace 覆盖度", "confidence", 15, aiRaw, []string{"周报 / AI 总结会生成 AITrace 或 fallback trace，作为可追溯信号。"}, []string{"ai_trace"}, 80),
	}
}

func makeScorecardCheck(key, name, category string, weight, raw int, evidence, sources []string, confidence int) ScorecardCheck {
	raw = clampInt(raw, 0, 10)
	weighted := (float64(raw) / 10) * float64(weight)
	return ScorecardCheck{
		Key:             key,
		Name:            name,
		Category:        category,
		Weight:          weight,
		RawScore:        raw,
		NormalizedScore: raw * 10,
		WeightedScore:   math.Round(weighted*10) / 10,
		Level:           checkLevel(raw),
		Evidence:        uniqueStrings(evidence),
		DataSources:     uniqueStrings(sources),
		Confidence:      clampInt(confidence, 0, 100),
	}
}

func weightedCheckScore(checks []ScorecardCheck) int {
	total := 0.0
	for _, check := range checks {
		total += (float64(check.RawScore) / 10) * float64(check.Weight)
	}
	return int(math.Round(total))
}

func checkLevel(raw int) string {
	if raw >= 9 {
		return "critical"
	}
	if raw >= 7 {
		return "high"
	}
	if raw >= 4 {
		return "medium"
	}
	return "low"
}

func confidenceLevelFromScore(score int) string {
	if score >= 80 {
		return "high"
	}
	if score >= 60 {
		return "medium"
	}
	return "low"
}

func fitLevelFromScore(score int) string {
	if score >= 85 {
		return "strong"
	}
	if score >= 70 {
		return "steady"
	}
	if score >= 60 {
		return "watch"
	}
	return "intervention"
}

func scorecardRiskType(checks []ScorecardCheck) string {
	top := checks[0]
	for _, check := range checks {
		if check.RawScore > top.RawScore {
			top = check
		}
	}
	return map[string]string{
		"task_delivery_risk":               "进度滞后",
		"weekly_narrative_risk":            "角色迷茫",
		"self_consistency_risk":            "自评异常",
		"mentor_feedback_gap_risk":         "反馈缺失",
		"ai_workflow_risk":                 "AI 协作不足",
		"communication_collaboration_risk": "沟通协作",
		"trend_deterioration_risk":         "趋势恶化",
	}[top.Key]
}

func scorecardRiskPenalty(riskLevel, severity string) int {
	penalty := fitRiskPenalty(riskLevel)
	penalty += fitFreshnessPenalty(severity)
	return minIntValue(20, penalty)
}

func adjustedRiskPenalty(penalty int, riskLevel string, reports []model.WeeklyReport, feedbacks []model.MentorFeedback, intervention model.Intervention, severity LatestReportSeverity) int {
	conditions := 0
	if len(reports) > 0 && ExtractReportSignals(reports[0].Content, parseWeeklySummary(reports[0])).Positive {
		conditions++
	}
	if confirmedFeedbackCount(feedbacks) > 0 {
		conditions++
	}
	if len(reports) > 0 && intervention.ID != 0 && (intervention.Status == "已沟通" || intervention.Status == "已缓解") && intervention.UpdatedAt.After(reports[0].CreatedAt) {
		conditions++
	}
	if conditions >= 2 && !severityAtLeast(severity.Severity, "critical") {
		penalty = int(math.Round(float64(penalty) * 0.7))
		if riskLevel == "红色" && penalty < 10 {
			penalty = 10
		}
	}
	return clampInt(penalty, 0, 20)
}

func dimensionsFromFitChecks(checks []ScorecardCheck) map[string]int {
	result := map[string]int{}
	for _, check := range checks {
		result[fitDimensionName(check.Key)] = check.NormalizedScore
	}
	return result
}

func fitDimensionName(key string) string {
	return map[string]string{
		"delivery_fit":               "任务完成度",
		"learning_agility_fit":       "学习敏捷度",
		"communication_fit":          "沟通协作",
		"business_understanding_fit": "业务理解",
		"ai_collaboration_fit":       "AI协作能力",
		"feedback_absorption_fit":    "反馈吸收情况",
	}[key]
}

func scorecardEvidenceSummary(riskChecks, fitChecks, confidenceChecks []ScorecardCheck, guardrails []string) []string {
	result := []string{}
	result = append(result, guardrails...)
	for _, check := range riskChecks {
		if check.RawScore >= 7 && len(check.Evidence) > 0 {
			result = append(result, check.Name+"："+check.Evidence[0])
		}
	}
	for _, check := range confidenceChecks {
		if check.RawScore <= 4 && len(check.Evidence) > 0 {
			result = append(result, "置信度不足 - "+check.Name+"："+check.Evidence[0])
		}
	}
	for _, check := range fitChecks {
		if check.RawScore >= 8 && len(check.Evidence) > 0 {
			result = append(result, "适岗优势 - "+check.Name+"："+check.Evidence[0])
		}
	}
	if len(result) == 0 {
		result = append(result, "Scorecard 未触发高风险保护线，建议保持每周结构化反馈和过程证据沉淀。")
	}
	return uniqueStrings(result)
}

func score10FromProgress(progress int) int {
	switch {
	case progress >= 90:
		return 10
	case progress >= 80:
		return 8
	case progress >= 70:
		return 6
	case progress >= 60:
		return 4
	default:
		return 2
	}
}

func score10FromPercent(value int) int {
	switch {
	case value >= 90:
		return 10
	case value >= 80:
		return 8
	case value >= 70:
		return 7
	case value >= 60:
		return 6
	case value >= 50:
		return 5
	default:
		return 3
	}
}

func allReportContent(reports []model.WeeklyReport) string {
	parts := []string{}
	for _, report := range reports {
		parts = append(parts, report.Content)
	}
	return strings.Join(parts, " ")
}

func allFeedbackContent(feedbacks []model.MentorFeedback) string {
	parts := []string{}
	for _, feedback := range feedbacks {
		parts = append(parts, feedback.Observation, feedback.AIDraft)
	}
	return strings.Join(parts, " ")
}

func emptyFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func riskAssessmentFromScorecard(scorecard ScorecardResult, intern model.Intern) RiskAssessment {
	evidence := scorecard.EvidenceSummary
	if len(evidence) == 0 {
		evidence = []string{"Scorecard 未触发高风险保护线，保持每周一次结构化反馈。"}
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

func fitAssessmentFromScorecard(scorecard ScorecardResult) FitAssessment {
	return FitAssessment{
		FitScore:           scorecard.FitScore,
		Dimensions:         scorecard.Dimensions,
		Evidence:           scorecardFitEvidence(scorecard),
		AdvantageTags:      scorecard.AdvantageTags,
		RiskTags:           scorecard.RiskTags,
		ConversionAdvice:   scorecard.ConversionAdvice,
		TalentPoolTag:      scorecard.TalentPoolTag,
		InterviewQuestions: scorecard.InterviewQuestions,
		RiskPenalty:        scorecard.RiskPenalty,
		Scorecard:          scorecard,
	}
}

func scorecardFitEvidence(scorecard ScorecardResult) []string {
	evidence := []string{}
	for _, check := range scorecard.FitChecks {
		if len(check.Evidence) > 0 {
			evidence = append(evidence, check.Name+" "+itoa(check.NormalizedScore)+"%： "+check.Evidence[0])
		}
	}
	if scorecard.RiskPenalty > 0 {
		evidence = append(evidence, "风险惩罚 -"+itoa(scorecard.RiskPenalty)+"：由当前风险等级、最新风险新鲜度和缓解证据共同决定。")
	}
	for _, guardrail := range scorecard.Guardrails {
		if strings.Contains(guardrail, "风险") {
			evidence = append(evidence, guardrail)
		}
	}
	return uniqueStrings(evidence)
}
