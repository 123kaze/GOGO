package service

import (
	"encoding/json"

	"intern-energy-station/server/internal/model"
)

const Disclaimer = "AI 仅作辅助参考，最终结论需由 HR / 导师 / 招聘确认"

type PhasePlan struct {
	Phase              string   `json:"phase"`
	StageGoal          string   `json:"stageGoal"`
	WeeklyTasks        []string `json:"weeklyTasks"`
	Deliverable        string   `json:"deliverable"`
	EvaluationStandard string   `json:"evaluationStandard"`
}

type InternDTO struct {
	ID                 uint           `json:"id"`
	Name               string         `json:"name"`
	Position           string         `json:"position"`
	Stage              string         `json:"stage"`
	Mentor             string         `json:"mentor"`
	MentorName         string         `json:"mentorName"`
	Progress           int            `json:"progress"`
	Fit                int            `json:"fit"`
	Risk               string         `json:"risk"`
	RiskLevel          string         `json:"riskLevel"`
	RiskType           string         `json:"riskType"`
	SelfScore          int            `json:"selfScore"`
	FeedbackDays       int            `json:"feedbackDays"`
	AIUsage            int            `json:"aiUsage"`
	Skills             map[string]int `json:"skills"`
	WeeklyLog          string         `json:"weeklyLog"`
	RiskEvidence       []string       `json:"riskEvidence"`
	InterventionPlan   string         `json:"interventionPlan"`
	FitEvidence        []string       `json:"fitEvidence"`
	ConversionAdvice   string         `json:"conversionAdvice"`
	FollowUpStatus     string         `json:"followUpStatus"`
	PhasePlan          []PhasePlan    `json:"phasePlan"`
	Owner              string         `json:"owner"`
	AdvantageTags      []string       `json:"advantageTags"`
	RiskTags           []string       `json:"riskTags"`
	TalentPoolTag      string         `json:"talentPoolTag"`
	InterviewQuestions []string       `json:"interviewQuestions"`
}

type ThreePartFeedback struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type WeeklySummary struct {
	BrightSpot        string   `json:"brightSpot"`
	Blocker           string   `json:"blocker"`
	NextStep          string   `json:"nextStep"`
	NeedMentorSupport string   `json:"needMentorSupport"`
	Highlights        []string `json:"highlights"`
	Blockers          []string `json:"blockers"`
	NextSuggestions   []string `json:"nextSuggestions"`
	NeedSupport       bool     `json:"needSupport"`
}

type InterventionInsight struct {
	Summary     string   `json:"summary"`
	TalkScript  string   `json:"talkScript"`
	Checkpoints []string `json:"checkpoints"`
	Disclaimer  string   `json:"disclaimer"`
}

func ToInternDTO(intern model.Intern) InternDTO {
	return InternDTO{
		ID:                 intern.ID,
		Name:               intern.Name,
		Position:           intern.Position,
		Stage:              intern.Stage,
		Mentor:             intern.MentorName,
		MentorName:         intern.MentorName,
		Progress:           intern.Progress,
		Fit:                intern.Fit,
		Risk:               intern.RiskLevel,
		RiskLevel:          intern.RiskLevel,
		RiskType:           intern.RiskType,
		SelfScore:          intern.SelfScore,
		FeedbackDays:       intern.FeedbackDays,
		AIUsage:            intern.AIUsage,
		Skills:             parseMapInt(intern.SkillsJSON),
		WeeklyLog:          intern.WeeklyLog,
		RiskEvidence:       parseStrings(intern.RiskEvidenceJSON),
		InterventionPlan:   intern.InterventionPlan,
		FitEvidence:        parseStrings(intern.FitEvidenceJSON),
		ConversionAdvice:   intern.ConversionAdvice,
		FollowUpStatus:     intern.FollowUpStatus,
		PhasePlan:          parsePhasePlan(intern.PhasePlanJSON),
		Owner:              intern.Owner,
		AdvantageTags:      parseStrings(intern.AdvantageTagsJSON),
		RiskTags:           parseStrings(intern.RiskTagsJSON),
		TalentPoolTag:      intern.TalentPoolTag,
		InterviewQuestions: parseStrings(intern.InterviewQuestions),
	}
}

func ToInternDTOs(interns []model.Intern) []InternDTO {
	result := make([]InternDTO, 0, len(interns))
	for _, intern := range interns {
		result = append(result, ToInternDTO(intern))
	}
	return result
}

func parseMapInt(raw string) map[string]int {
	var result map[string]int
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return map[string]int{}
	}
	return result
}

func parseStrings(raw string) []string {
	var result []string
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return []string{}
	}
	return result
}

func parsePhasePlan(raw string) []PhasePlan {
	var result []PhasePlan
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return []PhasePlan{}
	}
	return result
}

func toJSON(value any) string {
	bytes, _ := json.Marshal(value)
	return string(bytes)
}
