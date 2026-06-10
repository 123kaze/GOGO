package repository

import (
	"intern-energy-station/server/internal/model"

	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindIdentity(provider, providerUserID string) (model.AuthIdentity, error) {
	var identity model.AuthIdentity
	return identity, r.db.Where("provider = ? AND provider_user_id = ?", provider, providerUserID).First(&identity).Error
}

func (r *AuthRepository) FindIdentityByUserProvider(userID uint, provider string) (model.AuthIdentity, error) {
	var identity model.AuthIdentity
	return identity, r.db.Where("user_id = ? AND provider = ?", userID, provider).First(&identity).Error
}

func (r *AuthRepository) CreateIdentity(identity *model.AuthIdentity) error {
	return r.db.Create(identity).Error
}

func (r *AuthRepository) SaveIdentity(identity *model.AuthIdentity) error {
	return r.db.Save(identity).Error
}

func (r *AuthRepository) CreateAuditLog(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuthRepository) ListAuditLogs(limit int) ([]model.AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var logs []model.AuditLog
	return logs, r.db.Order("created_at desc").Limit(limit).Find(&logs).Error
}

func IsNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}
