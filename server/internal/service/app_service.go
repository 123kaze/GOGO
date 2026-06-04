package service

import (
	"encoding/json"
	"sort"

	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"
)

type AppService struct {
	repo *repository.Repository
	ai   *AIService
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
	InternID           uint     `json:"internId"`
	Name               string   `json:"name"`
	Position           string   `json:"position"`
	Fit                int      `json:"fit"`
	AdvantageTags      []string `json:"advantageTags"`
	RiskTags           []string `json:"riskTags"`
	FitEvidence        []string `json:"fitEvidence"`
	ConversionAdvice   string   `json:"conversionAdvice"`
	TalentPoolTag      string   `json:"talentPoolTag"`
	InterviewQuestions []string `json:"interviewQuestions"`
	ProcessEvidence    []string `json:"processEvidence"`
	Disclaimer         string   `json:"disclaimer"`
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

func NewAppService(repo *repository.Repository, ai *AIService) *AppService {
	return &AppService{repo: repo, ai: ai}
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

func (s *AppService) SubmitWeeklyReport(internID uint, week, content string, selfScore int) (model.WeeklyReport, WeeklySummary, error) {
	intern, err := s.GetIntern(internID)
	if err != nil {
		return model.WeeklyReport{}, WeeklySummary{}, err
	}
	summary := s.ai.WeeklySummary(intern, content)
	report := model.WeeklyReport{
		InternID:          internID,
		Week:              week,
		Content:           content,
		SelfScore:         selfScore,
		AISummaryJSON:     toJSON(summary),
		NeedMentorSupport: summary.NeedSupport,
	}
	if err := s.repo.CreateWeeklyReport(&report); err != nil {
		return model.WeeklyReport{}, WeeklySummary{}, err
	}
	_ = s.repo.UpsertInsight(&model.AIInsight{
		InternID:         internID,
		InsightType:      "weekly_summary",
		ResultJSON:       toJSON(summary),
		RiskLevel:        intern.Risk,
		ConfirmedByHuman: false,
	})
	return report, summary, nil
}

func (s *AppService) CreateMentorFeedbackDraft(internID uint, mentorName, observation string) (model.MentorFeedback, []ThreePartFeedback, error) {
	intern, err := s.GetIntern(internID)
	if err != nil {
		return model.MentorFeedback{}, nil, err
	}
	if mentorName == "" {
		mentorName = intern.Mentor
	}
	draft, template := s.ai.MentorFeedback(intern, observation)
	feedback := model.MentorFeedback{
		InternID:     internID,
		MentorName:   mentorName,
		Observation:  observation,
		AIDraft:      draft,
		TemplateJSON: toJSON(template),
		Confirmed:    false,
	}
	if err := s.repo.CreateMentorFeedback(&feedback); err != nil {
		return model.MentorFeedback{}, nil, err
	}
	_ = s.repo.UpsertInsight(&model.AIInsight{
		InternID:         internID,
		InsightType:      "mentor_feedback",
		ResultJSON:       toJSON(map[string]any{"draft": draft, "template": template}),
		RiskLevel:        intern.Risk,
		ConfirmedByHuman: false,
	})
	return feedback, template, nil
}

func (s *AppService) ConfirmMentorFeedback(id uint) (model.MentorFeedback, error) {
	feedback, err := s.repo.GetMentorFeedback(id)
	if err != nil {
		return feedback, err
	}
	feedback.Confirmed = true
	if err := s.repo.UpdateMentorFeedback(&feedback); err != nil {
		return feedback, err
	}
	return feedback, nil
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

func (s *AppService) UpdateInterventionStatus(internID uint, status string) (model.Intervention, error) {
	return s.repo.UpdateInterventionStatus(internID, status)
}

func (s *AppService) FitAnalysis(internID uint) (FitAnalysis, error) {
	intern, err := s.GetIntern(internID)
	if err != nil {
		return FitAnalysis{}, err
	}
	reports, _ := s.repo.ListWeeklyReports(internID)
	feedbacks, _ := s.repo.ListMentorFeedbacks(internID)
	processEvidence := append([]string{}, intern.FitEvidence...)
	if len(reports) > 0 {
		processEvidence = append(processEvidence, "最近周报已提交，AI 已提取成长亮点和导师支持信号。")
	}
	if len(feedbacks) > 0 {
		processEvidence = append(processEvidence, "导师反馈记录 "+itoa(len(feedbacks))+" 条，其中确认反馈会沉淀为过程证据。")
	}
	return FitAnalysis{
		InternID:           intern.ID,
		Name:               intern.Name,
		Position:           intern.Position,
		Fit:                intern.Fit,
		AdvantageTags:      intern.AdvantageTags,
		RiskTags:           intern.RiskTags,
		FitEvidence:        intern.FitEvidence,
		ConversionAdvice:   intern.ConversionAdvice,
		TalentPoolTag:      intern.TalentPoolTag,
		InterviewQuestions: intern.InterviewQuestions,
		ProcessEvidence:    processEvidence,
		Disclaimer:         Disclaimer,
	}, nil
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
