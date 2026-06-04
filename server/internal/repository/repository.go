package repository

import (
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

func (r *Repository) GetInterventionByIntern(internID uint) (model.Intervention, error) {
	var intervention model.Intervention
	return intervention, r.db.Where("intern_id = ?", internID).First(&intervention).Error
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
