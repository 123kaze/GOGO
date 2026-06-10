package service

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"
)

type AppService struct {
	repo       *repository.Repository
	ai         *AIService
	llm        *LLMService
	assessment *AssessmentService
	seedPath   string
}

type Stats struct {
	AvgProgress    int `json:"avgProgress"`
	AvgFit         int `json:"avgFit"`
	WatchCount     int `json:"watchCount"`
	ConfirmedCount int `json:"confirmedCount"`
}

type PositionMetric struct {
	Position string `json:"position"`
	Count    int    `json:"人数"`
	AvgRate  int    `json:"平均完成率"`
}

type TrendPoint struct {
	Week     string `json:"week"`
	Rate     int    `json:"完成率"`
	Feedback int    `json:"反馈率"`
	Risk     int    `json:"风险数"`
}

type HRDashboard struct {
	Stats        Stats               `json:"stats"`
	Trend        []TrendPoint        `json:"trend"`
	PositionData []PositionMetric    `json:"positionData"`
	WatchList    []InternDTO         `json:"watchList"`
	Focus        InternDTO           `json:"focus"`
	Intervention InterventionInsight `json:"intervention"`
	Disclaimer   string              `json:"disclaimer"`
}

type FitAnalysis struct {
	InternID               uint            `json:"internId"`
	Name                   string          `json:"name"`
	Position               string          `json:"position"`
	Fit                    int             `json:"fit"`
	Dimensions             map[string]int  `json:"dimensions"`
	AdvantageTags          []string        `json:"advantageTags"`
	RiskTags               []string        `json:"riskTags"`
	FitEvidence            []string        `json:"fitEvidence"`
	ConversionAdvice       string          `json:"conversionAdvice"`
	TalentPoolTag          string          `json:"talentPoolTag"`
	InterviewQuestions     []string        `json:"interviewQuestions"`
	ProcessEvidence        []string        `json:"processEvidence"`
	RiskPenalty            int             `json:"riskPenalty"`
	LLMConclusion          string          `json:"llmConclusion"`
	DevelopmentSuggestions []string        `json:"developmentSuggestions"`
	RiskExplanation        string          `json:"riskExplanation"`
	AITrace                AITraceDTO      `json:"aiTrace"`
	Scorecard              ScorecardResult `json:"scorecard"`
	Disclaimer             string          `json:"disclaimer"`
}

type SubmitWeeklyReportResult struct {
	Report        model.WeeklyReport `json:"report"`
	AISummary     WeeklySummary      `json:"aiSummary"`
	AISignals     WeeklyAISignals    `json:"aiSignals"`
	AITrace       AITraceDTO         `json:"aiTrace"`
	UpdatedIntern InternDTO          `json:"updatedIntern"`
	FitAnalysis   FitAnalysis        `json:"fitAnalysis"`
	Scorecard     ScorecardResult    `json:"scorecard"`
	Disclaimer    string             `json:"disclaimer"`
}

type MentorFeedbackDraftResult struct {
	Feedback          model.MentorFeedback `json:"feedback"`
	ThreePartFeedback []ThreePartFeedback  `json:"threePartFeedback"`
	MentorTalkScript  string               `json:"mentorTalkScript"`
	RiskReminder      string               `json:"riskReminder"`
	EvidenceUsed      []string             `json:"evidenceUsed"`
	AITrace           AITraceDTO           `json:"aiTrace"`
	Disclaimer        string               `json:"disclaimer"`
}

type ConfirmMentorFeedbackResult struct {
	Feedback      model.MentorFeedback `json:"feedback"`
	UpdatedIntern InternDTO            `json:"updatedIntern"`
	Message       string               `json:"message"`
	Disclaimer    string               `json:"disclaimer"`
}

type UpdateInterventionStatusResult struct {
	InternID       uint        `json:"internId"`
	Status         string      `json:"status"`
	Owner          string      `json:"owner"`
	NextCheckPoint string      `json:"nextCheckPoint"`
	UpdatedIntern  InternDTO   `json:"updatedIntern"`
	HRDashboard    HRDashboard `json:"hrDashboard"`
	Disclaimer     string      `json:"disclaimer"`
}

type ResetDemoDataResult struct {
	Interns     []InternDTO `json:"interns"`
	HRDashboard HRDashboard `json:"hrDashboard"`
	Message     string      `json:"message"`
	Disclaimer  string      `json:"disclaimer"`
}

type WeeklyReportDTO struct {
	ID                uint          `json:"id"`
	InternID          uint          `json:"internId"`
	Week              string        `json:"week"`
	Content           string        `json:"content"`
	SelfScore         int           `json:"selfScore"`
	AISummary         WeeklySummary `json:"aiSummary"`
	NeedMentorSupport bool          `json:"needMentorSupport"`
	CreatedAt         string        `json:"createdAt"`
}

type MentorFeedbackDTO struct {
	ID                uint                `json:"id"`
	InternID          uint                `json:"internId"`
	MentorName        string              `json:"mentorName"`
	Observation       string              `json:"observation"`
	AIDraft           string              `json:"aiDraft"`
	ThreePartFeedback []ThreePartFeedback `json:"threePartFeedback"`
	Confirmed         bool                `json:"confirmed"`
	CreatedAt         string              `json:"createdAt"`
}

func NewAppService(repo *repository.Repository, ai *AIService, seedPath string) *AppService {
	return &AppService{repo: repo, ai: ai, llm: NewLLMService(repo), assessment: NewAssessmentService(repo), seedPath: seedPath}
}

func (s *AppService) ListInterns(position, riskLevel string) ([]InternDTO, error) {
	interns, err := s.repo.ListInterns(position, riskLevel)
	if err != nil {
		return nil, err
	}
	return ToInternDTOs(interns), nil
}

func (s *AppService) GetIntern(id uint) (InternDTO, error) {
	intern, err := s.repo.GetIntern(id)
	if err != nil {
		return InternDTO{}, err
	}
	return ToInternDTO(intern), nil
}

func (s *AppService) HRDashboard() (HRDashboard, error) {
	interns, err := s.ListInterns("", "")
	if err != nil {
		return HRDashboard{}, err
	}
	watchList := getWatchList(interns)
	focus := interns[0]
	if len(watchList) > 0 {
		focus = watchList[0]
	}
	return HRDashboard{
		Stats:        stats(interns),
		Trend:        defaultTrend(),
		PositionData: positionData(interns),
		WatchList:    watchList,
		Focus:        focus,
		Intervention: s.ai.InterventionInsight(focus),
		Disclaimer:   Disclaimer,
	}, nil
}

func (s *AppService) ResetDemoData() (ResetDemoDataResult, error) {
	if err := s.repo.ResetDemoData(s.seedPath); err != nil {
		return ResetDemoDataResult{}, err
	}
	interns, err := s.ListInterns("", "")
	if err != nil {
		return ResetDemoDataResult{}, err
	}
	dashboard, err := s.HRDashboard()
	if err != nil {
		return ResetDemoDataResult{}, err
	}
	return ResetDemoDataResult{
		Interns:     interns,
		HRDashboard: dashboard,
		Message:     "演示数据已重置，可重新开始 3 分钟演示。",
		Disclaimer:  Disclaimer,
	}, nil
}

func (s *AppService) SubmitWeeklyReport(internID uint, week, content string, selfScore int) (SubmitWeeklyReportResult, error) {
	intern, err := s.GetIntern(internID)
	if err != nil {
		return SubmitWeeklyReportResult{}, err
	}
	summary := s.ai.WeeklySummary(intern, content)
	aiSignals, aiTrace := s.llm.GenerateWeeklySignals(intern, content, summary)
	summary = weeklySummaryFromSignals(intern, summary, aiSignals)
	signals := ExtractReportSignals(content, summary)
	if aiSignals.NeedsMentorSupport {
		signals.NeedSupport = true
	}
	report := model.WeeklyReport{
		InternID:          internID,
		Week:              week,
		Content:           content,
		SelfScore:         selfScore,
		AISummaryJSON:     toJSON(summary),
		NeedMentorSupport: summary.NeedSupport,
	}
	if err := s.repo.CreateWeeklyReport(&report); err != nil {
		return SubmitWeeklyReportResult{}, err
	}
	_ = s.repo.UpsertInsight(&model.AIInsight{
		InternID:         internID,
		InsightType:      "weekly_summary",
		ResultJSON:       toJSON(map[string]any{"summary": summary, "signals": signals, "aiSignals": aiSignals, "aiTrace": aiTrace}),
		RiskLevel:        intern.Risk,
		ConfirmedByHuman: false,
	})
	s.recordReportEvidence(report, signals, aiSignals)
	if err := s.assessment.RecalculateIntern(internID); err != nil {
		return SubmitWeeklyReportResult{}, err
	}
	updatedIntern, err := s.GetIntern(internID)
	if err != nil {
		return SubmitWeeklyReportResult{}, err
	}
	fitAnalysis, err := s.FitAnalysis(internID)
	if err != nil {
		return SubmitWeeklyReportResult{}, err
	}
	return SubmitWeeklyReportResult{
		Report:        report,
		AISummary:     summary,
		AISignals:     aiSignals,
		AITrace:       aiTrace,
		UpdatedIntern: updatedIntern,
		FitAnalysis:   fitAnalysis,
		Scorecard:     fitAnalysis.Scorecard,
		Disclaimer:    Disclaimer,
	}, nil
}

func (s *AppService) CreateMentorFeedbackDraft(internID uint, mentorName, observation string) (MentorFeedbackDraftResult, error) {
	intern, err := s.GetIntern(internID)
	if err != nil {
		return MentorFeedbackDraftResult{}, err
	}
	if mentorName == "" {
		mentorName = intern.Mentor
	}
	reports, _ := s.ListWeeklyReports(internID)
	aiFeedback, aiTrace := s.llm.GenerateMentorFeedback(intern, observation, reports[:minIntValue(len(reports), 3)])
	template := []ThreePartFeedback{
		{Title: "肯定已完成交付", Text: aiFeedback.PositiveFeedback},
		{Title: "指出一个具体可改进点", Text: aiFeedback.ImprovementPoint},
		{Title: "给出下周可验证动作", Text: aiFeedback.NextWeekAction},
	}
	draft := strings.Join([]string{
		aiFeedback.PositiveFeedback,
		aiFeedback.ImprovementPoint,
		aiFeedback.NextWeekAction,
	}, "\n")
	feedback := model.MentorFeedback{
		InternID:     internID,
		MentorName:   mentorName,
		Observation:  observation,
		AIDraft:      draft,
		TemplateJSON: toJSON(template),
		Confirmed:    false,
	}
	if err := s.repo.CreateMentorFeedback(&feedback); err != nil {
		return MentorFeedbackDraftResult{}, err
	}
	_ = s.repo.UpsertInsight(&model.AIInsight{
		InternID:         internID,
		InsightType:      "mentor_feedback",
		ResultJSON:       toJSON(map[string]any{"draft": draft, "template": template, "mentorTalkScript": aiFeedback.MentorTalkScript, "evidenceUsed": aiFeedback.EvidenceUsed, "aiTrace": aiTrace}),
		RiskLevel:        intern.Risk,
		ConfirmedByHuman: false,
	})
	return MentorFeedbackDraftResult{
		Feedback:          feedback,
		ThreePartFeedback: template,
		MentorTalkScript:  aiFeedback.MentorTalkScript,
		RiskReminder:      aiFeedback.RiskReminder,
		EvidenceUsed:      aiFeedback.EvidenceUsed,
		AITrace:           aiTrace,
		Disclaimer:        Disclaimer,
	}, nil
}

func (s *AppService) GetMentorFeedback(id uint) (model.MentorFeedback, error) {
	return s.repo.GetMentorFeedback(id)
}

func (s *AppService) ConfirmMentorFeedback(id uint) (ConfirmMentorFeedbackResult, error) {
	feedback, err := s.repo.GetMentorFeedback(id)
	if err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}
	feedback.Confirmed = true
	if err := s.repo.UpdateMentorFeedback(&feedback); err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}

	intern, err := s.repo.GetIntern(feedback.InternID)
	if err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}
	intern.FeedbackDays = 1
	intern.FollowUpStatus = "已沟通"
	if err := s.repo.UpdateIntern(&intern); err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}
	if intervention, err := s.repo.GetInterventionByIntern(feedback.InternID); err == nil {
		intervention.Status = "已沟通"
		_ = s.repo.SaveIntervention(&intervention)
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    feedback.InternID,
		SourceType:  "mentor_feedback",
		SourceID:    feedback.ID,
		EventType:   "feedback_confirmed",
		SignalKey:   "mentor_feedback_confirmed",
		Polarity:    "positive",
		Confidence:  86,
		Reliability: 85,
		Content:     "导师已确认反馈：“" + trimForEvidence(feedback.Observation) + "”，已同步至 HR 看板并记录为过程证据。",
		Weight:      18,
		OccurredAt:  time.Now(),
	})
	if err := s.assessment.RecalculateIntern(feedback.InternID); err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}
	updatedIntern, err := s.GetIntern(feedback.InternID)
	if err != nil {
		return ConfirmMentorFeedbackResult{}, err
	}
	return ConfirmMentorFeedbackResult{
		Feedback:      feedback,
		UpdatedIntern: updatedIntern,
		Message:       "已同步至 HR 看板 / 已记录为过程证据",
		Disclaimer:    Disclaimer,
	}, nil
}

func (s *AppService) ListWeeklyReports(internID uint) ([]WeeklyReportDTO, error) {
	reports, err := s.repo.ListWeeklyReports(internID)
	if err != nil {
		return nil, err
	}
	result := []WeeklyReportDTO{}
	for _, report := range reports {
		var summary WeeklySummary
		_ = json.Unmarshal([]byte(report.AISummaryJSON), &summary)
		result = append(result, WeeklyReportDTO{
			ID:                report.ID,
			InternID:          report.InternID,
			Week:              report.Week,
			Content:           report.Content,
			SelfScore:         report.SelfScore,
			AISummary:         summary,
			NeedMentorSupport: report.NeedMentorSupport,
			CreatedAt:         report.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return result, nil
}

func (s *AppService) ListMentorFeedbacks(internID uint) ([]MentorFeedbackDTO, error) {
	feedbacks, err := s.repo.ListMentorFeedbacks(internID)
	if err != nil {
		return nil, err
	}
	result := []MentorFeedbackDTO{}
	for _, feedback := range feedbacks {
		var template []ThreePartFeedback
		_ = json.Unmarshal([]byte(feedback.TemplateJSON), &template)
		result = append(result, MentorFeedbackDTO{
			ID:                feedback.ID,
			InternID:          feedback.InternID,
			MentorName:        feedback.MentorName,
			Observation:       feedback.Observation,
			AIDraft:           feedback.AIDraft,
			ThreePartFeedback: template,
			Confirmed:         feedback.Confirmed,
			CreatedAt:         feedback.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return result, nil
}

func (s *AppService) UpdateInterventionStatus(internID uint, status string) (UpdateInterventionStatusResult, error) {
	intervention, err := s.repo.UpdateInterventionStatus(internID, status)
	if err != nil {
		return UpdateInterventionStatusResult{}, err
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "intervention",
		SourceID:    intervention.ID,
		EventType:   "intervention_updated",
		SignalKey:   "hr_intervention_status",
		Polarity:    interventionPolarity(status),
		Confidence:  82,
		Reliability: 80,
		Content:     "HR 将跟进状态更新为“" + status + "”，规则引擎将其作为风险缓解或持续观察证据。",
		Weight:      14,
		OccurredAt:  time.Now(),
	})
	if err := s.assessment.RecalculateIntern(internID); err != nil {
		return UpdateInterventionStatusResult{}, err
	}
	updatedIntern, err := s.GetIntern(internID)
	if err != nil {
		return UpdateInterventionStatusResult{}, err
	}
	dashboard, err := s.HRDashboard()
	if err != nil {
		return UpdateInterventionStatusResult{}, err
	}
	intervention, _ = s.repo.GetInterventionByIntern(internID)
	return UpdateInterventionStatusResult{
		InternID:       internID,
		Status:         intervention.Status,
		Owner:          intervention.Owner,
		NextCheckPoint: intervention.NextCheckPoint,
		UpdatedIntern:  updatedIntern,
		HRDashboard:    dashboard,
		Disclaimer:     Disclaimer,
	}, nil
}

func (s *AppService) FitAnalysis(internID uint) (FitAnalysis, error) {
	intern, err := s.repo.GetIntern(internID)
	if err != nil {
		return FitAnalysis{}, err
	}
	reports, err := s.repo.ListWeeklyReports(internID)
	if err != nil {
		return FitAnalysis{}, err
	}
	feedbacks, err := s.repo.ListMentorFeedbacks(internID)
	if err != nil {
		return FitAnalysis{}, err
	}
	intervention, _ := s.repo.GetInterventionByIntern(internID)
	scorecard := s.assessment.BuildScorecardAssessment(intern, reports, feedbacks, intervention)
	assessment := fitAssessmentFromScorecard(scorecard)
	processEvidence := s.processEvidence(internID, assessment.Evidence)
	internDTO := ToInternDTO(intern)
	baseAnalysis := FitAnalysis{
		InternID:           intern.ID,
		Name:               intern.Name,
		Position:           intern.Position,
		Fit:                assessment.FitScore,
		Dimensions:         assessment.Dimensions,
		AdvantageTags:      assessment.AdvantageTags,
		RiskTags:           assessment.RiskTags,
		FitEvidence:        assessment.Evidence,
		ConversionAdvice:   assessment.ConversionAdvice,
		TalentPoolTag:      assessment.TalentPoolTag,
		InterviewQuestions: assessment.InterviewQuestions,
		ProcessEvidence:    processEvidence,
		RiskPenalty:        assessment.RiskPenalty,
		Scorecard:          scorecard,
		Disclaimer:         Disclaimer,
	}
	fitAI, aiTrace := s.llm.GenerateFitConclusion(internDTO, baseAnalysis)
	baseAnalysis.LLMConclusion = fitAI.LLMConclusion
	baseAnalysis.InterviewQuestions = fitAI.InterviewQuestions
	baseAnalysis.DevelopmentSuggestions = fitAI.DevelopmentSuggestions
	baseAnalysis.RiskExplanation = fitAI.RiskExplanation
	baseAnalysis.AITrace = aiTrace
	return baseAnalysis, nil
}

func (s *AppService) HRInterventionAdvice(internID uint) (HRInterventionAdvice, error) {
	internModel, err := s.repo.GetIntern(internID)
	if err != nil {
		return HRInterventionAdvice{}, err
	}
	intern := ToInternDTO(internModel)
	advice, _ := s.llm.GenerateHRInterventionAdvice(intern)
	reports, _ := s.repo.ListWeeklyReports(internID)
	feedbacks, _ := s.repo.ListMentorFeedbacks(internID)
	intervention, _ := s.repo.GetInterventionByIntern(internID)
	advice.Scorecard = s.assessment.BuildScorecardAssessment(internModel, reports, feedbacks, intervention)
	return advice, nil
}

func (s *AppService) recordReportEvidence(report model.WeeklyReport, signals ReportSignals, aiSignals WeeklyAISignals) {
	if signals.NeedSupport {
		helpWords := signals.HelpWords
		if len(helpWords) == 0 {
			helpWords = aiSignals.ConfusionSignals
		}
		if len(helpWords) == 0 {
			helpWords = []string{"需要导师支持"}
		}
		content := "周报出现“" + strings.Join(helpWords, " / ") + "”等迷茫或求助信号，需要导师支持。"
		_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
			InternID:    report.InternID,
			SourceType:  "weekly_report",
			SourceID:    report.ID,
			EventType:   "risk_signal",
			SignalKey:   "weekly_confusion_support",
			Polarity:    "negative",
			Confidence:  scorePercent(aiSignals.Confidence, 76),
			Reliability: 70,
			Content:     content,
			Weight:      22,
			OccurredAt:  report.CreatedAt,
		})
	}
	if len(aiSignals.EmotionSignals) > 0 {
		_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
			InternID:    report.InternID,
			SourceType:  "weekly_report",
			SourceID:    report.ID,
			EventType:   "risk_signal",
			SignalKey:   "weekly_emotion_signal",
			Polarity:    "negative",
			Confidence:  scorePercent(aiSignals.Confidence, 72),
			Reliability: 70,
			Content:     "AI 从周报中抽取到情绪信号：“" + strings.Join(aiSignals.EmotionSignals, " / ") + "”，需要结合任务节奏人工确认。",
			Weight:      14,
			OccurredAt:  report.CreatedAt,
		})
	}
	if signals.Positive {
		_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
			InternID:    report.InternID,
			SourceType:  "weekly_report",
			SourceID:    report.ID,
			EventType:   "positive_signal",
			SignalKey:   "weekly_initiative_signal",
			Polarity:    "positive",
			Confidence:  scorePercent(aiSignals.Confidence, 78),
			Reliability: 70,
			Content:     "周报出现“" + strings.Join(signals.GoodWords, " / ") + "”等主动复盘或优化信号，可作为成长趋势证据。",
			Weight:      12,
			OccurredAt:  report.CreatedAt,
		})
	}
	if !signals.NeedSupport && !signals.Positive {
		_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
			InternID:    report.InternID,
			SourceType:  "weekly_report",
			SourceID:    report.ID,
			EventType:   "system_assessment",
			SignalKey:   "weekly_submitted",
			Polarity:    "neutral",
			Confidence:  scorePercent(aiSignals.Confidence, 70),
			Reliability: 70,
			Content:     "周报已提交，规则引擎纳入任务完成率、自评分和过程表达进行重算。",
			Weight:      8,
			OccurredAt:  report.CreatedAt,
		})
	}
}

func weeklySummaryFromSignals(intern InternDTO, fallback WeeklySummary, signals WeeklyAISignals) WeeklySummary {
	summary := fallback
	if len(signals.Highlights) > 0 {
		summary.Highlights = signals.Highlights
		summary.BrightSpot = signals.Highlights[0]
	}
	if len(signals.Blockers) > 0 {
		summary.Blockers = signals.Blockers
		summary.Blocker = signals.Blockers[0]
	}
	if signals.SuggestedMentorAction != "" {
		summary.NextStep = signals.SuggestedMentorAction
	}
	if signals.NeedsMentorSupport {
		summary.NeedSupport = true
		summary.NeedMentorSupport = "需要导师支持：" + signals.SuggestedMentorAction
	}
	if summary.NextStep == "" {
		summary.NextStep = "下周建议围绕“问题、尝试、结果、下一步”提交一份 " + intern.Position + " 岗结构化复盘。"
	}
	return summary
}

func (s *AppService) processEvidence(internID uint, fallback []string) []string {
	events, err := s.repo.ListEvidenceEvents(internID)
	if err != nil || len(events) == 0 {
		return fallback
	}
	result := []string{}
	for _, event := range events {
		result = append(result, event.Content)
	}
	if len(result) < 4 {
		result = append(result, fallback...)
	}
	return uniqueStrings(result)
}

func trimForEvidence(text string) string {
	text = strings.TrimSpace(text)
	if len([]rune(text)) <= 42 {
		return text
	}
	return string([]rune(text)[:42]) + "..."
}

func interventionPolarity(status string) string {
	if status == "已沟通" || status == "已缓解" {
		return "positive"
	}
	if status == "待跟进" {
		return "neutral"
	}
	return "neutral"
}

func scorePercent(score float64, fallback int) int {
	if score <= 0 {
		return fallback
	}
	if score <= 1 {
		return clampInt(int(score*100+0.5), 0, 100)
	}
	return clampInt(int(score+0.5), 0, 100)
}

func stats(interns []InternDTO) Stats {
	totalProgress := 0
	totalFit := 0
	watchCount := 0
	confirmedCount := 0
	for _, intern := range interns {
		totalProgress += intern.Progress
		totalFit += intern.Fit
		if intern.Risk == "红色" || intern.Risk == "橙色" {
			watchCount++
		}
		if intern.FollowUpStatus != "待跟进" {
			confirmedCount++
		}
	}
	length := len(interns)
	if length == 0 {
		return Stats{}
	}
	return Stats{
		AvgProgress:    totalProgress / length,
		AvgFit:         totalFit / length,
		WatchCount:     watchCount,
		ConfirmedCount: confirmedCount,
	}
}

func getWatchList(interns []InternDTO) []InternDTO {
	rank := map[string]int{"红色": 4, "橙色": 3, "黄色": 2, "绿色": 1}
	result := []InternDTO{}
	for _, intern := range interns {
		if intern.Risk != "绿色" {
			result = append(result, intern)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if rank[result[i].Risk] == rank[result[j].Risk] {
			return result[i].Progress < result[j].Progress
		}
		return rank[result[i].Risk] > rank[result[j].Risk]
	})
	return result
}

func positionData(interns []InternDTO) []PositionMetric {
	positions := []string{"研发", "产品", "销售"}
	result := []PositionMetric{}
	for _, position := range positions {
		total := 0
		count := 0
		for _, intern := range interns {
			if intern.Position == position {
				count++
				total += intern.Progress
			}
		}
		avg := 0
		if count > 0 {
			avg = total / count
		}
		result = append(result, PositionMetric{Position: position, Count: count, AvgRate: avg})
	}
	return result
}

func defaultTrend() []TrendPoint {
	return []TrendPoint{
		{Week: "W1", Rate: 58, Feedback: 42, Risk: 8},
		{Week: "W2", Rate: 66, Feedback: 55, Risk: 6},
		{Week: "W3", Rate: 72, Feedback: 68, Risk: 5},
		{Week: "W4", Rate: 79, Feedback: 76, Risk: 4},
		{Week: "W5", Rate: 84, Feedback: 82, Risk: 3},
	}
}
