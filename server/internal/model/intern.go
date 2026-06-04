package model

import "time"

type Intern struct {
	ID                 uint   `gorm:"primaryKey" json:"id"`
	Name               string `gorm:"not null" json:"name"`
	Position           string `gorm:"index" json:"position"`
	Stage              string `json:"stage"`
	MentorName         string `json:"mentorName"`
	Progress           int    `json:"progress"`
	Fit                int    `json:"fit"`
	RiskLevel          string `gorm:"index" json:"riskLevel"`
	RiskType           string `json:"riskType"`
	SelfScore          int    `json:"selfScore"`
	FeedbackDays       int    `json:"feedbackDays"`
	AIUsage            int    `json:"aiUsage"`
	WeeklyLog          string `gorm:"type:text" json:"weeklyLog"`
	FollowUpStatus     string `json:"followUpStatus"`
	Owner              string `json:"owner"`
	SkillsJSON         string `gorm:"type:text" json:"-"`
	RiskEvidenceJSON   string `gorm:"type:text" json:"-"`
	InterventionPlan   string `gorm:"type:text" json:"interventionPlan"`
	FitEvidenceJSON    string `gorm:"type:text" json:"-"`
	ConversionAdvice   string `json:"conversionAdvice"`
	PhasePlanJSON      string `gorm:"type:text" json:"-"`
	AdvantageTagsJSON  string `gorm:"type:text" json:"-"`
	RiskTagsJSON       string `gorm:"type:text" json:"-"`
	TalentPoolTag      string `json:"talentPoolTag"`
	InterviewQuestions string `gorm:"type:text" json:"-"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type WeeklyReport struct {
	ID                uint   `gorm:"primaryKey" json:"id"`
	InternID          uint   `gorm:"index" json:"internId"`
	Week              string `json:"week"`
	Content           string `gorm:"type:text" json:"content"`
	SelfScore         int    `json:"selfScore"`
	AISummaryJSON     string `gorm:"type:text" json:"-"`
	NeedMentorSupport bool   `json:"needMentorSupport"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type MentorFeedback struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	InternID     uint   `gorm:"index" json:"internId"`
	MentorName   string `json:"mentorName"`
	Observation  string `gorm:"type:text" json:"observation"`
	AIDraft      string `gorm:"type:text" json:"aiDraft"`
	TemplateJSON string `gorm:"type:text" json:"-"`
	Confirmed    bool   `json:"confirmed"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AIInsight struct {
	ID               uint   `gorm:"primaryKey" json:"id"`
	InternID         uint   `gorm:"index" json:"internId"`
	InsightType      string `gorm:"index" json:"insightType"`
	ResultJSON       string `gorm:"type:text" json:"-"`
	RiskLevel        string `json:"riskLevel"`
	ConfirmedByHuman bool   `json:"confirmedByHuman"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Intervention struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	InternID       uint   `gorm:"uniqueIndex" json:"internId"`
	RiskLevel      string `json:"riskLevel"`
	Suggestion     string `gorm:"type:text" json:"suggestion"`
	Owner          string `json:"owner"`
	Status         string `json:"status"`
	NextCheckPoint string `gorm:"type:text" json:"nextCheckPoint"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
