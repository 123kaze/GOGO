package repository

import (
	"strings"

	seeddb "intern-energy-station/server/internal/db"
	"intern-energy-station/server/internal/model"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListInterns(position, riskLevel string) ([]model.Intern, error) {
	query := r.db.Order("id asc")
	if position != "" {
		query = query.Where("position = ?", position)
	}
	if riskLevel != "" {
		query = query.Where("risk_level = ?", riskLevel)
	}

	var interns []model.Intern
	return interns, query.Find(&interns).Error
}

func (r *Repository) GetIntern(id uint) (model.Intern, error) {
	var intern model.Intern
	return intern, r.db.First(&intern, id).Error
}

func (r *Repository) UpdateIntern(intern *model.Intern) error {
	return r.db.Save(intern).Error
}

func (r *Repository) CreateWeeklyReport(report *model.WeeklyReport) error {
	return r.db.Create(report).Error
}

func (r *Repository) ListWeeklyReports(internID uint) ([]model.WeeklyReport, error) {
	var reports []model.WeeklyReport
	return reports, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&reports).Error
}

func (r *Repository) GetWeeklyReport(id uint) (model.WeeklyReport, error) {
	var report model.WeeklyReport
	return report, r.db.First(&report, id).Error
}

func (r *Repository) UpdateWeeklyReport(report *model.WeeklyReport) error {
	return r.db.Save(report).Error
}

func (r *Repository) CreateMentorFeedback(feedback *model.MentorFeedback) error {
	return r.db.Create(feedback).Error
}

func (r *Repository) GetMentorFeedback(id uint) (model.MentorFeedback, error) {
	var feedback model.MentorFeedback
	return feedback, r.db.First(&feedback, id).Error
}

func (r *Repository) UpdateMentorFeedback(feedback *model.MentorFeedback) error {
	return r.db.Save(feedback).Error
}

func (r *Repository) ListMentorFeedbacks(internID uint) ([]model.MentorFeedback, error) {
	var feedbacks []model.MentorFeedback
	return feedbacks, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&feedbacks).Error
}

func (r *Repository) UpsertInsight(insight *model.AIInsight) error {
	return r.db.Create(insight).Error
}

func (r *Repository) CreateAITrace(trace *model.AITrace) error {
	return r.db.Create(trace).Error
}

func (r *Repository) GetInterventionByIntern(internID uint) (model.Intervention, error) {
	var intervention model.Intervention
	return intervention, r.db.Where("intern_id = ?", internID).First(&intervention).Error
}

func (r *Repository) SaveIntervention(intervention *model.Intervention) error {
	return r.db.Save(intervention).Error
}

func (r *Repository) UpdateInterventionStatus(internID uint, status string) (model.Intervention, error) {
	intervention, err := r.GetInterventionByIntern(internID)
	if err != nil {
		return intervention, err
	}
	intervention.Status = status
	if err := r.db.Save(&intervention).Error; err != nil {
		return intervention, err
	}
	if err := r.db.Model(&model.Intern{}).Where("id = ?", internID).Update("follow_up_status", status).Error; err != nil {
		return intervention, err
	}
	return intervention, nil
}

func (r *Repository) CreateEvidenceEvent(event *model.EvidenceEvent) error {
	return r.db.Create(event).Error
}

func (r *Repository) ListEvidenceEvents(internID uint) ([]model.EvidenceEvent, error) {
	var events []model.EvidenceEvent
	return events, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&events).Error
}

func (r *Repository) ListWorkArtifacts(internID uint) ([]model.WorkArtifact, error) {
	var artifacts []model.WorkArtifact
	return artifacts, r.db.Where("intern_id = ?", internID).Order("submitted_at desc, created_at desc").Find(&artifacts).Error
}

func (r *Repository) CreateWorkArtifact(artifact *model.WorkArtifact) error {
	return r.db.Create(artifact).Error
}

func (r *Repository) GetWorkArtifact(id uint) (model.WorkArtifact, error) {
	var artifact model.WorkArtifact
	return artifact, r.db.First(&artifact, id).Error
}

func (r *Repository) SaveWorkArtifact(artifact *model.WorkArtifact) error {
	return r.db.Save(artifact).Error
}

func (r *Repository) CreateReviewDimensionScore(score *model.ReviewDimensionScore) error {
	return r.db.Create(score).Error
}

func (r *Repository) ListReviewDimensionScores(reviewType string, reviewID uint) ([]model.ReviewDimensionScore, error) {
	var scores []model.ReviewDimensionScore
	return scores, r.db.Where("review_type = ? AND review_id = ?", reviewType, reviewID).Order("id asc").Find(&scores).Error
}

func (r *Repository) ListMentorReviews(internID uint) ([]model.MentorReview, error) {
	var reviews []model.MentorReview
	return reviews, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&reviews).Error
}

func (r *Repository) CreateMentorReview(review *model.MentorReview, dimensions []model.ReviewDimensionScore) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(review).Error; err != nil {
			return err
		}
		for index := range dimensions {
			dimensions[index].ReviewID = review.ID
			dimensions[index].ReviewType = "mentor"
			if err := tx.Create(&dimensions[index]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) ListHRReviews(internID uint) ([]model.HRReview, error) {
	var reviews []model.HRReview
	return reviews, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&reviews).Error
}

func (r *Repository) CreateHRReview(review *model.HRReview) error {
	return r.db.Create(review).Error
}

func (r *Repository) ListTalentPoolRecords(status string) ([]model.TalentPoolRecord, error) {
	query := r.db.Order("updated_at desc")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var records []model.TalentPoolRecord
	return records, query.Find(&records).Error
}

func (r *Repository) GetTalentPoolRecordByIntern(internID uint) (model.TalentPoolRecord, error) {
	var record model.TalentPoolRecord
	return record, r.db.Where("intern_id = ?", internID).Order("updated_at desc").First(&record).Error
}

func (r *Repository) SaveTalentPoolRecord(record *model.TalentPoolRecord) error {
	return r.db.Save(record).Error
}

func (r *Repository) CreateTalentPoolDecision(decision *model.TalentPoolDecision) error {
	return r.db.Create(decision).Error
}

func (r *Repository) ListTalentPoolDecisions(recordID uint) ([]model.TalentPoolDecision, error) {
	var decisions []model.TalentPoolDecision
	return decisions, r.db.Where("talent_pool_record_id = ?", recordID).Order("created_at desc").Find(&decisions).Error
}

func (r *Repository) CreateCalibrationSession(session *model.CalibrationSession) error {
	return r.db.Create(session).Error
}

func (r *Repository) GetCalibrationSession(id uint) (model.CalibrationSession, error) {
	var session model.CalibrationSession
	return session, r.db.First(&session, id).Error
}

func (r *Repository) SaveCalibrationSession(session *model.CalibrationSession) error {
	return r.db.Save(session).Error
}

func (r *Repository) ListCalibrationSessions(internID uint) ([]model.CalibrationSession, error) {
	var sessions []model.CalibrationSession
	return sessions, r.db.Where("intern_id = ?", internID).Order("created_at desc").Find(&sessions).Error
}

func (r *Repository) CreateCalibrationComment(comment *model.CalibrationComment) error {
	return r.db.Create(comment).Error
}

func (r *Repository) ListCalibrationComments(sessionID uint) ([]model.CalibrationComment, error) {
	var comments []model.CalibrationComment
	return comments, r.db.Where("session_id = ?", sessionID).Order("created_at asc").Find(&comments).Error
}

func (r *Repository) ResetDemoData(seedPath string) error {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		tables := []any{
			&model.CalibrationComment{},
			&model.CalibrationSession{},
			&model.TalentPoolDecision{},
			&model.TalentPoolRecord{},
			&model.HRReview{},
			&model.ReviewDimensionScore{},
			&model.MentorReview{},
			&model.WorkArtifact{},
			&model.EvidenceEvent{},
			&model.AIInsight{},
			&model.AITrace{},
			&model.WeeklyReport{},
			&model.MentorFeedback{},
			&model.Intervention{},
			&model.Intern{},
		}
		for _, table := range tables {
			if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`
			DELETE FROM sqlite_sequence
			WHERE name IN (
				'interns',
				'weekly_reports',
				'mentor_feedbacks',
				'ai_insights',
				'ai_traces',
				'evidence_events',
				'work_artifacts',
				'mentor_reviews',
				'review_dimension_scores',
				'h_r_reviews',
				'hr_reviews',
				'talent_pool_records',
				'talent_pool_decisions',
				'calibration_sessions',
				'calibration_comments',
				'interventions'
			)
		`).Error; err != nil && !strings.Contains(strings.ToLower(err.Error()), "no such table") {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	return seeddb.Seed(r.db, seedPath)
}
