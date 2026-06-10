package model

import "time"

type Intern struct {
	ID                 uint   `gorm:"primaryKey" json:"id"`
	Name               string `gorm:"not null" json:"name"`
	Position           string `gorm:"index" json:"position"`
	Stage              string `json:"stage"`
	MentorName         string `json:"mentorName"`
	Progress           int    `json:"progress"`
	ProgressBase       int    `json:"-"`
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

type AITrace struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	InternID      uint   `gorm:"index" json:"internId"`
	Scenario      string `gorm:"index" json:"scenario"`
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	PromptVersion string `json:"promptVersion"`
	InputPreview  string `gorm:"type:text" json:"inputPreview"`
	OutputPreview string `gorm:"type:text" json:"outputPreview"`
	UsedFallback  bool   `json:"usedFallback"`
	LatencyMs     int    `json:"latencyMs"`
	ErrorMessage  string `gorm:"type:text" json:"errorMessage"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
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

type EvidenceEvent struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	InternID    uint   `gorm:"index" json:"internId"`
	SourceType  string `gorm:"index" json:"sourceType"`
	SourceID    uint   `json:"sourceId"`
	EventType   string `gorm:"index" json:"eventType"`
	SignalKey   string `gorm:"index" json:"signalKey"`
	Polarity    string `json:"polarity"`
	Confidence  int    `json:"confidence"`
	Reliability int    `json:"reliability"`
	Content     string `gorm:"type:text" json:"content"`
	Weight      int    `json:"weight"`
	OccurredAt  time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type WorkArtifact struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	InternID       uint      `gorm:"index" json:"internId"`
	TaskID         *uint     `json:"taskId"`
	Title          string    `json:"title"`
	Type           string    `json:"type"`
	Description    string    `gorm:"type:text" json:"description"`
	Link           string    `json:"link"`
	SelfReflection string    `gorm:"type:text" json:"selfReflection"`
	Status         string    `gorm:"index" json:"status"`
	SubmittedAt    time.Time `json:"submittedAt"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type MentorReview struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	InternID            uint      `gorm:"index" json:"internId"`
	MentorUserID        uint      `gorm:"index" json:"mentorUserId"`
	ReviewCycle         string    `gorm:"index" json:"reviewCycle"`
	OverallScore        int       `json:"overallScore"`
	RecommendTalentPool bool      `json:"recommendTalentPool"`
	RecommendationLevel string    `json:"recommendationLevel"`
	Comment             string    `gorm:"type:text" json:"comment"`
	Evidence            string    `gorm:"type:text" json:"evidence"`
	NextAction          string    `gorm:"type:text" json:"nextAction"`
	Status              string    `gorm:"index" json:"status"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type ReviewDimensionScore struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ReviewID   uint      `gorm:"index" json:"reviewId"`
	ReviewType string    `gorm:"index" json:"reviewType"`
	Dimension  string    `json:"dimension"`
	Score      int       `json:"score"`
	Evidence   string    `gorm:"type:text" json:"evidence"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type HRReview struct {
	ID                     uint      `gorm:"primaryKey" json:"id"`
	InternID               uint      `gorm:"index" json:"internId"`
	HRUserID               uint      `gorm:"index" json:"hrUserId"`
	ReviewCycle            string    `gorm:"index" json:"reviewCycle"`
	IntegrationScore       int       `json:"integrationScore"`
	StabilityScore         int       `json:"stabilityScore"`
	GrowthTrendScore       int       `json:"growthTrendScore"`
	RiskManageabilityScore int       `json:"riskManageabilityScore"`
	ConversionValueScore   int       `json:"conversionValueScore"`
	Comment                string    `gorm:"type:text" json:"comment"`
	RiskNote               string    `gorm:"type:text" json:"riskNote"`
	Status                 string    `gorm:"index" json:"status"`
	CreatedAt              time.Time `json:"createdAt"`
	UpdatedAt              time.Time `json:"updatedAt"`
}

type TalentPoolRecord struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	InternID           uint       `gorm:"index" json:"internId"`
	Status             string     `gorm:"index" json:"status"`
	Source             string     `json:"source"`
	CurrentOwnerUserID uint       `json:"currentOwnerUserId"`
	Reason             string     `gorm:"type:text" json:"reason"`
	EvidenceSummary    string     `gorm:"type:text" json:"evidenceSummary"`
	NextReviewAt       *time.Time `json:"nextReviewAt"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

type TalentPoolDecision struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	TalentPoolRecordID uint      `gorm:"index" json:"talentPoolRecordId"`
	OperatorUserID     uint      `gorm:"index" json:"operatorUserId"`
	Action             string    `gorm:"index" json:"action"`
	FromStatus         string    `json:"fromStatus"`
	ToStatus           string    `json:"toStatus"`
	Reason             string    `gorm:"type:text" json:"reason"`
	Evidence           string    `gorm:"type:text" json:"evidence"`
	CreatedAt          time.Time `json:"createdAt"`
}

type CalibrationSession struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	InternID              uint      `gorm:"index" json:"internId"`
	CreatedByUserID       uint      `gorm:"index" json:"createdByUserId"`
	Status                string    `gorm:"index" json:"status"`
	Topic                 string    `json:"topic"`
	Summary               string    `gorm:"type:text" json:"summary"`
	FinalTalentPoolStatus string    `json:"finalTalentPoolStatus"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

type CalibrationComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SessionID uint      `gorm:"index" json:"sessionId"`
	UserID    uint      `gorm:"index" json:"userId"`
	Role      string    `json:"role"`
	Comment   string    `gorm:"type:text" json:"comment"`
	CreatedAt time.Time `json:"createdAt"`
}
