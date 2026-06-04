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
		&model.Intervention{},
	); err != nil {
		return nil, err
	}

	return database, nil
}
