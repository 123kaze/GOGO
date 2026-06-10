package service

import (
	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"
)

type AuditService struct {
	authRepo *repository.AuthRepository
}

func NewAuditService(authRepo *repository.AuthRepository) *AuditService {
	return &AuditService{authRepo: authRepo}
}

func (s *AuditService) Record(userID uint, action, target, detail, ip, userAgent string) {
	if s == nil || s.authRepo == nil {
		return
	}
	_ = s.authRepo.CreateAuditLog(&model.AuditLog{
		UserID:    userID,
		Action:    action,
		Target:    target,
		Detail:    detail,
		IP:        ip,
		UserAgent: userAgent,
	})
}

func (s *AuditService) List(limit int) ([]model.AuditLog, error) {
	return s.authRepo.ListAuditLogs(limit)
}
