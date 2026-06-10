package service

import (
	"errors"
	"strings"
	"time"

	"intern-energy-station/server/internal/model"

	"gorm.io/gorm"
)

type DimensionScoreInput struct {
	Dimension string `json:"dimension"`
	Score     int    `json:"score"`
	Evidence  string `json:"evidence"`
}

type ArtifactReviewInput struct {
	Status     string                `json:"status"`
	Comment    string                `json:"comment"`
	Dimensions []DimensionScoreInput `json:"dimensions"`
}

type MentorReviewInput struct {
	ReviewCycle         string                `json:"reviewCycle"`
	OverallScore        int                   `json:"overallScore"`
	RecommendTalentPool bool                  `json:"recommendTalentPool"`
	RecommendationLevel string                `json:"recommendationLevel"`
	Comment             string                `json:"comment"`
	Evidence            string                `json:"evidence"`
	NextAction          string                `json:"nextAction"`
	Status              string                `json:"status"`
	Dimensions          []DimensionScoreInput `json:"dimensions"`
}

type TalentPoolDecisionInput struct {
	Action       string `json:"action"`
	ToStatus     string `json:"toStatus"`
	Reason       string `json:"reason"`
	Evidence     string `json:"evidence"`
	NextReviewAt string `json:"nextReviewAt"`
}

type RoleActionInput struct {
	ActionType string `json:"actionType"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	NextStep   string `json:"nextStep"`
	Polarity   string `json:"polarity"`
}

type RoleActionResult struct {
	Event      model.EvidenceEvent `json:"event"`
	Evaluation EvaluationSummary   `json:"evaluation"`
	Disclaimer string              `json:"disclaimer"`
}

type EvaluationSummary struct {
	PerformanceScore     int            `json:"performanceScore"`
	PotentialScore       int            `json:"potentialScore"`
	FitScore             int            `json:"fitScore"`
	TalentPoolSuggestion string         `json:"talentPoolSuggestion"`
	ScoreBreakdown       map[string]int `json:"scoreBreakdown"`
	EvidenceSummary      []string       `json:"evidenceSummary"`
	ConflictWarnings     []string       `json:"conflictWarnings"`
	MissingEvidence      []string       `json:"missingEvidence"`
	ConfidenceScore      int            `json:"confidenceScore"`
	Disclaimer           string         `json:"disclaimer"`
}

type TalentPoolDetail struct {
	Record     model.TalentPoolRecord     `json:"record"`
	Decisions  []model.TalentPoolDecision `json:"decisions"`
	Evaluation EvaluationSummary          `json:"evaluation"`
	Disclaimer string                     `json:"disclaimer"`
}

func (s *AppService) ListWorkArtifacts(internID uint) ([]model.WorkArtifact, error) {
	return s.repo.ListWorkArtifacts(internID)
}

func (s *AppService) GetArtifactForPermission(artifactID uint) (model.WorkArtifact, error) {
	return s.repo.GetWorkArtifact(artifactID)
}

func (s *AppService) CreateWorkArtifact(internID uint, artifact model.WorkArtifact) (model.WorkArtifact, error) {
	artifact.InternID = internID
	artifact.Status = defaultString(artifact.Status, "submitted")
	if artifact.SubmittedAt.IsZero() {
		artifact.SubmittedAt = time.Now()
	}
	if err := s.repo.CreateWorkArtifact(&artifact); err != nil {
		return artifact, err
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "work_artifact",
		SourceID:    artifact.ID,
		EventType:   "artifact_submitted",
		SignalKey:   "artifact_submitted",
		Polarity:    "positive",
		Confidence:  82,
		Reliability: 78,
		Content:     "实习生提交交付物：“" + artifact.Title + "”，类型为“" + artifact.Type + "”。",
		Weight:      16,
		OccurredAt:  artifact.SubmittedAt,
	})
	return artifact, nil
}

func (s *AppService) ReviewWorkArtifact(artifactID uint, input ArtifactReviewInput) (model.WorkArtifact, error) {
	artifact, err := s.repo.GetWorkArtifact(artifactID)
	if err != nil {
		return artifact, err
	}
	if input.Status != "" {
		artifact.Status = input.Status
	}
	if artifact.Status == "" {
		artifact.Status = "reviewed"
	}
	if err := s.repo.SaveWorkArtifact(&artifact); err != nil {
		return artifact, err
	}
	for _, item := range input.Dimensions {
		_ = s.repo.CreateReviewDimensionScore(&model.ReviewDimensionScore{
			ReviewID:   artifact.ID,
			ReviewType: "artifact",
			Dimension:  item.Dimension,
			Score:      clampInt(item.Score, 1, 5),
			Evidence:   item.Evidence,
		})
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    artifact.InternID,
		SourceType:  "work_artifact",
		SourceID:    artifact.ID,
		EventType:   "artifact_reviewed",
		SignalKey:   "artifact_quality_review",
		Polarity:    artifactPolarity(artifact.Status),
		Confidence:  84,
		Reliability: 82,
		Content:     "导师评价交付物：“" + artifact.Title + "”，状态为“" + artifact.Status + "”。" + input.Comment,
		Weight:      18,
		OccurredAt:  time.Now(),
	})
	return artifact, nil
}

func (s *AppService) ListMentorReviews(internID uint) ([]model.MentorReview, error) {
	return s.repo.ListMentorReviews(internID)
}

func (s *AppService) CreateMentorReview(internID, userID uint, input MentorReviewInput) (model.MentorReview, error) {
	review := model.MentorReview{
		InternID:            internID,
		MentorUserID:        userID,
		ReviewCycle:         defaultString(input.ReviewCycle, "week_current"),
		OverallScore:        clampInt(input.OverallScore, 1, 5),
		RecommendTalentPool: input.RecommendTalentPool,
		RecommendationLevel: defaultString(input.RecommendationLevel, "observe"),
		Comment:             input.Comment,
		Evidence:            input.Evidence,
		NextAction:          input.NextAction,
		Status:              defaultString(input.Status, "submitted"),
	}
	dimensions := dimensionInputsToModels(input.Dimensions, "mentor")
	if err := s.repo.CreateMentorReview(&review, dimensions); err != nil {
		return review, err
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "mentor_review",
		SourceID:    review.ID,
		EventType:   "mentor_review_submitted",
		SignalKey:   "mentor_performance_review",
		Polarity:    reviewPolarity(review.OverallScore),
		Confidence:  88,
		Reliability: 88,
		Content:     "导师提交阶段评价，总评 " + itoa(review.OverallScore) + "/5，推荐等级“" + review.RecommendationLevel + "”。",
		Weight:      24,
		OccurredAt:  time.Now(),
	})
	return review, nil
}

func (s *AppService) DraftMentorReview(internID uint) (map[string]any, error) {
	intern, err := s.repo.GetIntern(internID)
	if err != nil {
		return nil, err
	}
	reports, _ := s.repo.ListWeeklyReports(internID)
	feedbacks, _ := s.repo.ListMentorFeedbacks(internID)
	intervention, _ := s.repo.GetInterventionByIntern(internID)
	scorecard := s.assessment.BuildScorecardAssessment(intern, reports, feedbacks, intervention)
	suggested := []DimensionScoreInput{
		{Dimension: "任务完成质量", Score: score5(scorecard.Dimensions["任务完成度"]), Evidence: "来自任务完成率和交付节奏。"},
		{Dimension: "学习吸收能力", Score: score5(scorecard.Dimensions["学习敏捷度"]), Evidence: "来自周报主动复盘和导师反馈吸收。"},
		{Dimension: "主动性", Score: score5(scorecard.Dimensions["学习敏捷度"]), Evidence: "来自主动复盘、补充资料和优化信号。"},
		{Dimension: "沟通协作", Score: score5(scorecard.Dimensions["沟通协作"]), Evidence: "来自周报表达、会议沟通和反馈记录。"},
		{Dimension: "岗位基础能力", Score: score5(scorecard.Dimensions["业务理解"]), Evidence: "来自岗位任务与业务目标的关联表达。"},
		{Dimension: "AI 协作能力", Score: score5(scorecard.Dimensions["AI协作能力"]), Evidence: "来自 AIUsage 与周报中的 AI 工作流。"},
		{Dimension: "可靠性", Score: score5(100 - scorecard.RiskScore), Evidence: "来自风险 Scorecard 和交付稳定性。"},
	}
	return map[string]any{
		"internId":            internID,
		"suggestedDimensions": suggested,
		"overallScore":        score5((scorecard.FitScore + scorecard.ConfidenceScore) / 2),
		"recommendationLevel": recommendationLevelFromScorecard(scorecard),
		"comment":             "AI 生成评价草稿，最终评分由导师确认。建议结合交付物、周报和 1v1 观察复核。",
		"evidence":            strings.Join(scorecard.EvidenceSummary[:minIntValue(len(scorecard.EvidenceSummary), 3)], "；"),
		"nextAction":          "下周围绕 Scorecard 中最高风险 check 制定一个可验证交付动作。",
		"scorecard":           scorecard,
		"disclaimer":          Disclaimer,
	}, nil
}

func (s *AppService) ListHRReviews(internID uint) ([]model.HRReview, error) {
	return s.repo.ListHRReviews(internID)
}

func (s *AppService) CreateHRReview(internID, userID uint, review model.HRReview) (model.HRReview, error) {
	review.InternID = internID
	review.HRUserID = userID
	review.ReviewCycle = defaultString(review.ReviewCycle, "week_current")
	review.Status = defaultString(review.Status, "submitted")
	review.IntegrationScore = clampInt(review.IntegrationScore, 1, 5)
	review.StabilityScore = clampInt(review.StabilityScore, 1, 5)
	review.GrowthTrendScore = clampInt(review.GrowthTrendScore, 1, 5)
	review.RiskManageabilityScore = clampInt(review.RiskManageabilityScore, 1, 5)
	review.ConversionValueScore = clampInt(review.ConversionValueScore, 1, 5)
	if err := s.repo.CreateHRReview(&review); err != nil {
		return review, err
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "hr_review",
		SourceID:    review.ID,
		EventType:   "hr_review_submitted",
		SignalKey:   "hr_growth_observation",
		Polarity:    reviewPolarity((review.IntegrationScore + review.GrowthTrendScore + review.ConversionValueScore) / 3),
		Confidence:  84,
		Reliability: 84,
		Content:     "HR 提交成长观察，融入 " + itoa(review.IntegrationScore) + "/5，成长趋势 " + itoa(review.GrowthTrendScore) + "/5。",
		Weight:      20,
		OccurredAt:  time.Now(),
	})
	return review, nil
}

func (s *AppService) TalentPoolDetail(internID uint) (TalentPoolDetail, error) {
	record, err := s.repo.GetTalentPoolRecordByIntern(internID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return TalentPoolDetail{}, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		record = model.TalentPoolRecord{InternID: internID, Status: "not_in_pool", Source: "system_suggestion"}
	}
	decisions := []model.TalentPoolDecision{}
	if record.ID != 0 {
		decisions, _ = s.repo.ListTalentPoolDecisions(record.ID)
	}
	evaluation, _ := s.EvaluationSummary(internID)
	return TalentPoolDetail{Record: record, Decisions: decisions, Evaluation: evaluation, Disclaimer: Disclaimer}, nil
}

func (s *AppService) ListTalentPool(status string) ([]TalentPoolDetail, error) {
	records, err := s.repo.ListTalentPoolRecords(status)
	if err != nil {
		return nil, err
	}
	result := []TalentPoolDetail{}
	for _, record := range records {
		detail, err := s.TalentPoolDetail(record.InternID)
		if err == nil {
			result = append(result, detail)
		}
	}
	return result, nil
}

func (s *AppService) ApplyTalentPoolDecision(internID, userID uint, input TalentPoolDecisionInput) (TalentPoolDetail, error) {
	record, err := s.repo.GetTalentPoolRecordByIntern(internID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return TalentPoolDetail{}, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		record = model.TalentPoolRecord{InternID: internID, Status: "not_in_pool", Source: "recruiter"}
	}
	fromStatus := record.Status
	record.Status = defaultString(input.ToStatus, statusFromAction(input.Action))
	record.Source = "recruiter"
	record.CurrentOwnerUserID = userID
	record.Reason = input.Reason
	record.EvidenceSummary = input.Evidence
	if input.NextReviewAt != "" {
		if parsed, err := time.Parse("2006-01-02", input.NextReviewAt); err == nil {
			record.NextReviewAt = &parsed
		}
	}
	if err := s.repo.SaveTalentPoolRecord(&record); err != nil {
		return TalentPoolDetail{}, err
	}
	decision := model.TalentPoolDecision{
		TalentPoolRecordID: record.ID,
		OperatorUserID:     userID,
		Action:             input.Action,
		FromStatus:         fromStatus,
		ToStatus:           record.Status,
		Reason:             input.Reason,
		Evidence:           input.Evidence,
	}
	if err := s.repo.CreateTalentPoolDecision(&decision); err != nil {
		return TalentPoolDetail{}, err
	}
	_ = s.repo.CreateEvidenceEvent(&model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "talent_pool",
		SourceID:    record.ID,
		EventType:   "talent_pool_decision",
		SignalKey:   "talent_pool_" + input.Action,
		Polarity:    talentPolarity(record.Status),
		Confidence:  86,
		Reliability: 86,
		Content:     "人才池状态从“" + fromStatus + "”更新为“" + record.Status + "”，原因：" + input.Reason,
		Weight:      18,
		OccurredAt:  time.Now(),
	})
	return s.TalentPoolDetail(internID)
}

func (s *AppService) CreateRoleAction(internID uint, user model.User, input RoleActionInput) (RoleActionResult, error) {
	title := defaultString(input.Title, roleActionTitle(user.Role, input.ActionType))
	content := defaultString(input.Content, "已记录一次角色协同动作。")
	nextStep := defaultString(input.NextStep, "下周例会前复核动作是否完成。")
	polarity := defaultString(input.Polarity, roleActionPolarity(input.ActionType))
	actionType := defaultString(input.ActionType, "role_note")
	event := model.EvidenceEvent{
		InternID:    internID,
		SourceType:  "role_action",
		SourceID:    user.ID,
		EventType:   actionType,
		SignalKey:   actionType,
		Polarity:    polarity,
		Confidence:  82,
		Reliability: roleReliability(user.Role),
		Content:     roleLabel(user.Role) + "“" + user.Name + "”记录动作【" + title + "】：" + content + " 下一步：" + nextStep,
		Weight:      roleActionWeight(user.Role),
		OccurredAt:  time.Now(),
	}
	if err := s.repo.CreateEvidenceEvent(&event); err != nil {
		return RoleActionResult{}, err
	}
	evaluation, _ := s.EvaluationSummary(internID)
	return RoleActionResult{Event: event, Evaluation: evaluation, Disclaimer: Disclaimer}, nil
}

func (s *AppService) CreateCalibrationSession(internID, userID uint, session model.CalibrationSession) (model.CalibrationSession, error) {
	session.InternID = internID
	session.CreatedByUserID = userID
	session.Status = defaultString(session.Status, "open")
	session.Topic = defaultString(session.Topic, "阶段评价校准")
	if err := s.repo.CreateCalibrationSession(&session); err != nil {
		return session, err
	}
	return session, nil
}

func (s *AppService) ListCalibrationSessions(internID uint) ([]model.CalibrationSession, error) {
	return s.repo.ListCalibrationSessions(internID)
}

func (s *AppService) GetCalibrationForPermission(sessionID uint) (model.CalibrationSession, error) {
	return s.repo.GetCalibrationSession(sessionID)
}

func (s *AppService) AddCalibrationComment(sessionID, userID uint, role, comment string) (model.CalibrationComment, error) {
	item := model.CalibrationComment{SessionID: sessionID, UserID: userID, Role: role, Comment: comment}
	if err := s.repo.CreateCalibrationComment(&item); err != nil {
		return item, err
	}
	return item, nil
}

func (s *AppService) CompleteCalibration(sessionID uint, finalStatus, summary string) (model.CalibrationSession, error) {
	session, err := s.repo.GetCalibrationSession(sessionID)
	if err != nil {
		return session, err
	}
	session.Status = "completed"
	session.FinalTalentPoolStatus = finalStatus
	session.Summary = summary
	if err := s.repo.SaveCalibrationSession(&session); err != nil {
		return session, err
	}
	return session, nil
}

func (s *AppService) EvaluationSummary(internID uint) (EvaluationSummary, error) {
	intern, err := s.repo.GetIntern(internID)
	if err != nil {
		return EvaluationSummary{}, err
	}
	reports, _ := s.repo.ListWeeklyReports(internID)
	feedbacks, _ := s.repo.ListMentorFeedbacks(internID)
	intervention, _ := s.repo.GetInterventionByIntern(internID)
	scorecard := s.assessment.BuildScorecardAssessment(intern, reports, feedbacks, intervention)
	artifacts, _ := s.repo.ListWorkArtifacts(internID)
	mentorReviews, _ := s.repo.ListMentorReviews(internID)
	hrReviews, _ := s.repo.ListHRReviews(internID)
	talent, _ := s.repo.GetTalentPoolRecordByIntern(internID)
	calibrations, _ := s.repo.ListCalibrationSessions(internID)

	mentorScore := latestMentorScore(mentorReviews)
	artifactScore := artifactQualityScore(s.repo, artifacts)
	hrScore := latestHRScore(hrReviews)
	aiSignalScore := clampInt(100-scorecard.RiskScore+(scorecard.ConfidenceScore/5), 0, 100)

	performance := weightedPercent([]weightedPart{
		{mentorScore, 40},
		{artifactScore, 25},
		{hrScore, 20},
		{aiSignalScore, 15},
	})
	potential := weightedPercent([]weightedPart{
		{scorecard.Dimensions["学习敏捷度"], 30},
		{dimensionFromReviews(mentorReviews, "主动性", scorecard.Dimensions["学习敏捷度"]), 25},
		{scorecard.Dimensions["反馈吸收情况"], 20},
		{scorecard.Dimensions["AI协作能力"], 15},
		{scorecard.FitScore, 10},
	})
	fitScore := weightedPercent([]weightedPart{
		{scorecard.Dimensions["业务理解"], 35},
		{scorecard.Dimensions["任务完成度"], 25},
		{scorecard.Dimensions["沟通协作"], 15},
		{scorecard.Dimensions["业务理解"], 15},
		{100 - scorecard.RiskPenalty*5, 10},
	})
	confidence := evidenceConfidence(mentorReviews, hrReviews, artifacts, reports, scorecard, calibrations)
	missing := missingEvidence(mentorReviews, hrReviews, artifacts, reports, calibrations)
	warnings := conflictWarnings(intern, mentorReviews, hrReviews, talent, scorecard, confidence)
	suggestion := talentPoolSuggestion(performance, potential, scorecard.RiskLevel, confidence)

	return EvaluationSummary{
		PerformanceScore:     performance,
		PotentialScore:       potential,
		FitScore:             fitScore,
		TalentPoolSuggestion: suggestion,
		ScoreBreakdown: map[string]int{
			"导师工作评价":  mentorScore,
			"工作交付物质量": artifactScore,
			"HR 观察评价": hrScore,
			"AI 过程信号": aiSignalScore,
		},
		EvidenceSummary:  evaluationEvidence(intern, mentorReviews, hrReviews, artifacts, scorecard),
		ConflictWarnings: warnings,
		MissingEvidence:  missing,
		ConfidenceScore:  confidence,
		Disclaimer:       Disclaimer,
	}, nil
}

type weightedPart struct {
	score  int
	weight int
}

func weightedPercent(parts []weightedPart) int {
	total := 0
	weight := 0
	for _, part := range parts {
		total += clampInt(part.score, 0, 100) * part.weight
		weight += part.weight
	}
	if weight == 0 {
		return 0
	}
	return (total + weight/2) / weight
}

func latestMentorScore(reviews []model.MentorReview) int {
	if len(reviews) == 0 {
		return 50
	}
	return reviews[0].OverallScore * 20
}

func latestHRScore(reviews []model.HRReview) int {
	if len(reviews) == 0 {
		return 50
	}
	review := reviews[0]
	return ((review.IntegrationScore + review.StabilityScore + review.GrowthTrendScore + review.RiskManageabilityScore + review.ConversionValueScore) * 20) / 5
}

func artifactQualityScore(repo any, artifacts []model.WorkArtifact) int {
	if len(artifacts) == 0 {
		return 50
	}
	reviewed := 0
	for _, artifact := range artifacts {
		if artifact.Status == "reviewed" {
			reviewed += 85
		} else if artifact.Status == "needs_revision" {
			reviewed += 55
		} else {
			reviewed += 70
		}
	}
	return reviewed / len(artifacts)
}

func dimensionFromReviews(reviews []model.MentorReview, dimension string, fallback int) int {
	if len(reviews) == 0 {
		return fallback
	}
	for _, review := range reviews {
		if strings.Contains(review.Comment+review.Evidence, dimension) {
			return review.OverallScore * 20
		}
	}
	return reviews[0].OverallScore * 20
}

func evidenceConfidence(mentorReviews []model.MentorReview, hrReviews []model.HRReview, artifacts []model.WorkArtifact, reports []model.WeeklyReport, scorecard ScorecardResult, calibrations []model.CalibrationSession) int {
	score := 0
	if len(mentorReviews) > 0 {
		score += 25
	}
	if len(hrReviews) > 0 {
		score += 20
	}
	if len(artifacts) > 0 {
		score += 20
	}
	if len(reports) > 0 {
		score += 15
	}
	if scorecard.ConfidenceScore >= 60 {
		score += 10
	}
	if len(calibrations) > 0 {
		score += 10
	}
	return clampInt(score, 0, 100)
}

func missingEvidence(mentorReviews []model.MentorReview, hrReviews []model.HRReview, artifacts []model.WorkArtifact, reports []model.WeeklyReport, calibrations []model.CalibrationSession) []string {
	missing := []string{}
	if len(mentorReviews) == 0 {
		missing = append(missing, "缺少导师阶段评价")
	}
	if len(hrReviews) == 0 {
		missing = append(missing, "缺少 HR 观察评价")
	}
	if len(artifacts) == 0 {
		missing = append(missing, "缺少工作交付物")
	}
	if len(reports) == 0 {
		missing = append(missing, "缺少周报过程信号")
	}
	if len(calibrations) == 0 {
		missing = append(missing, "尚未完成多人校准")
	}
	return missing
}

func conflictWarnings(intern model.Intern, mentorReviews []model.MentorReview, hrReviews []model.HRReview, talent model.TalentPoolRecord, scorecard ScorecardResult, confidence int) []string {
	warnings := []string{}
	if len(mentorReviews) > 0 && mentorReviews[0].OverallScore >= 4 && intern.Progress < 70 {
		warnings = append(warnings, "导师评分较高，但任务完成率低于 70%，建议校准评分依据。")
	}
	if len(mentorReviews) > 0 && mentorReviews[0].RecommendationLevel == "strong_recommend" && (scorecard.RiskLevel == "橙色" || scorecard.RiskLevel == "红色") {
		warnings = append(warnings, "AI 风险较高但导师强推荐，建议 HR 发起校准。")
	}
	if len(hrReviews) > 0 && hrReviews[0].RiskManageabilityScore <= 2 && (talent.Status == "in_pool" || talent.Status == "conversion_candidate") {
		warnings = append(warnings, "HR 认为风险可干预性低，但人才池状态偏积极，建议招聘复核。")
	}
	if confidence < 60 && (talent.Status == "in_pool" || talent.Status == "conversion_candidate") {
		warnings = append(warnings, "信息不足却进入人才池，建议补齐导师评价和交付物证据。")
	}
	return warnings
}

func evaluationEvidence(intern model.Intern, mentorReviews []model.MentorReview, hrReviews []model.HRReview, artifacts []model.WorkArtifact, scorecard ScorecardResult) []string {
	evidence := []string{
		"任务完成率 " + itoa(intern.Progress) + "%，当前风险 " + scorecard.RiskLevel + "。",
	}
	if len(mentorReviews) > 0 {
		evidence = append(evidence, "导师总评 "+itoa(mentorReviews[0].OverallScore)+"/5："+mentorReviews[0].Evidence)
	}
	if len(hrReviews) > 0 {
		evidence = append(evidence, "HR 观察：融入 "+itoa(hrReviews[0].IntegrationScore)+"/5，转化价值 "+itoa(hrReviews[0].ConversionValueScore)+"/5。")
	}
	if len(artifacts) > 0 {
		evidence = append(evidence, "已提交交付物 "+itoa(len(artifacts))+" 个，最近交付物：“"+artifacts[0].Title+"”。")
	}
	evidence = append(evidence, scorecard.EvidenceSummary[:minIntValue(len(scorecard.EvidenceSummary), 2)]...)
	return uniqueStrings(evidence)
}

func talentPoolSuggestion(performance, potential int, riskLevel string, confidence int) string {
	if confidence < 60 {
		return "insufficient_evidence"
	}
	if riskLevel == "红色" {
		return "not_recommend"
	}
	if performance >= 85 && potential >= 80 {
		return "strong_recommend"
	}
	if performance >= 75 && potential >= 70 {
		return "recommend"
	}
	if performance >= 60 {
		return "observe"
	}
	return "not_recommend"
}

func recommendationLevelFromScorecard(scorecard ScorecardResult) string {
	if scorecard.ConfidenceScore < 60 {
		return "observe"
	}
	if scorecard.RiskLevel == "红色" {
		return "not_recommend"
	}
	if scorecard.FitScore >= 85 && scorecard.ConversionAdvice == "强推荐" {
		return "strong_recommend"
	}
	if scorecard.FitScore >= 75 {
		return "recommend"
	}
	return "observe"
}

func dimensionInputsToModels(inputs []DimensionScoreInput, reviewType string) []model.ReviewDimensionScore {
	result := []model.ReviewDimensionScore{}
	for _, item := range inputs {
		result = append(result, model.ReviewDimensionScore{
			ReviewType: reviewType,
			Dimension:  item.Dimension,
			Score:      clampInt(item.Score, 1, 5),
			Evidence:   item.Evidence,
		})
	}
	return result
}

func score5(percent int) int {
	switch {
	case percent >= 90:
		return 5
	case percent >= 75:
		return 4
	case percent >= 60:
		return 3
	case percent >= 45:
		return 2
	default:
		return 1
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func artifactPolarity(status string) string {
	if status == "needs_revision" {
		return "negative"
	}
	if status == "reviewed" {
		return "positive"
	}
	return "neutral"
}

func reviewPolarity(score int) string {
	if score >= 4 {
		return "positive"
	}
	if score <= 2 {
		return "negative"
	}
	return "neutral"
}

func statusFromAction(action string) string {
	return map[string]string{
		"nominate":                 "nominated",
		"approve":                  "in_pool",
		"observe":                  "observe",
		"reject":                   "rejected",
		"remove":                   "removed",
		"set_conversion_candidate": "conversion_candidate",
		"key_cultivation":          "key_cultivation",
	}[action]
}

func talentPolarity(status string) string {
	if status == "rejected" || status == "removed" {
		return "negative"
	}
	if status == "in_pool" || status == "conversion_candidate" || status == "key_cultivation" {
		return "positive"
	}
	return "neutral"
}

func roleActionTitle(role, actionType string) string {
	defaults := map[string]map[string]string{
		model.RoleIntern: {
			"request_mentor_support":  "请求导师支持",
			"submit_learning_goal":    "记录学习目标",
			"request_artifact_review": "申请交付物复评",
		},
		model.RoleMentor: {
			"schedule_1on1":      "安排 1v1",
			"request_revision":   "要求交付物返工",
			"request_hr_support": "请求 HR 协同",
		},
		model.RoleHR: {
			"request_mentor_review": "要求导师补评",
			"schedule_hr_interview": "安排融入访谈",
			"open_calibration_todo": "标记校准待办",
		},
		model.RoleRecruiter: {
			"schedule_interview":       "安排招聘面谈",
			"request_business_recheck": "请求业务复评",
			"set_recheck_reminder":     "设置复评提醒",
		},
		model.RoleAdmin: {
			"demo_note": "管理员演示备注",
		},
	}
	if roleDefaults, ok := defaults[role]; ok {
		if value, ok := roleDefaults[actionType]; ok {
			return value
		}
	}
	return "记录协同动作"
}

func roleLabel(role string) string {
	return map[string]string{
		model.RoleIntern:    "实习生",
		model.RoleMentor:    "导师",
		model.RoleHR:        "HR",
		model.RoleRecruiter: "招聘",
		model.RoleAdmin:     "管理员",
	}[role]
}

func roleActionPolarity(actionType string) string {
	if strings.Contains(actionType, "request_revision") || strings.Contains(actionType, "support") || strings.Contains(actionType, "todo") {
		return "neutral"
	}
	if strings.Contains(actionType, "goal") || strings.Contains(actionType, "interview") || strings.Contains(actionType, "review") {
		return "positive"
	}
	return "neutral"
}

func roleReliability(role string) int {
	return map[string]int{
		model.RoleIntern:    70,
		model.RoleMentor:    88,
		model.RoleHR:        86,
		model.RoleRecruiter: 84,
		model.RoleAdmin:     90,
	}[role]
}

func roleActionWeight(role string) int {
	return map[string]int{
		model.RoleIntern:    12,
		model.RoleMentor:    18,
		model.RoleHR:        18,
		model.RoleRecruiter: 16,
		model.RoleAdmin:     12,
	}[role]
}
