package db

import (
	"intern-energy-station/server/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(databaseURL string) (*gorm.DB, error) {
	database, err := gorm.Open(sqlite.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := database.AutoMigrate(
		&model.Intern{},
		&model.WeeklyReport{},
		&model.MentorFeedback{},
		&model.AIInsight{},
		&model.AITrace{},
		&model.Intervention{},
		&model.EvidenceEvent{},
		&model.WorkArtifact{},
		&model.MentorReview{},
		&model.ReviewDimensionScore{},
		&model.HRReview{},
		&model.TalentPoolRecord{},
		&model.TalentPoolDecision{},
		&model.CalibrationSession{},
		&model.CalibrationComment{},
		&model.User{},
		&model.AuthIdentity{},
		&model.AuditLog{},
	); err != nil {
		return nil, err
	}

	return database, nil
}
