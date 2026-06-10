package service

import (
	"intern-energy-station/server/internal/model"
	"intern-energy-station/server/internal/repository"
)

type PermissionService struct {
	repo *repository.Repository
}

func NewPermissionService(repo *repository.Repository) *PermissionService {
	return &PermissionService{repo: repo}
}

func (s *PermissionService) CanViewIntern(user model.User, internID uint) bool {
	switch user.Role {
	case model.RoleAdmin, model.RoleHR, model.RoleRecruiter:
		return true
	case model.RoleIntern:
		return user.InternID != nil && *user.InternID == internID
	case model.RoleMentor:
		return s.isMentorOf(user, internID)
	default:
		return false
	}
}

func (s *PermissionService) CanViewGrowthPath(user model.User, internID uint) bool {
	if user.Role == model.RoleRecruiter {
		return false
	}
	return s.CanViewIntern(user, internID)
}

func (s *PermissionService) CanSubmitWeeklyReport(user model.User, internID uint) bool {
	if user.Role == model.RoleAdmin || user.Role == model.RoleHR {
		return true
	}
	return user.Role == model.RoleIntern && user.InternID != nil && *user.InternID == internID
}

func (s *PermissionService) CanCreateMentorFeedback(user model.User, internID uint) bool {
	if user.Role == model.RoleAdmin || user.Role == model.RoleHR {
		return true
	}
	return user.Role == model.RoleMentor && s.isMentorOf(user, internID)
}

func (s *PermissionService) CanConfirmMentorFeedback(user model.User, internID uint) bool {
	return s.CanCreateMentorFeedback(user, internID)
}

func (s *PermissionService) CanUpdateIntervention(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR
}

func (s *PermissionService) CanSubmitArtifact(user model.User, internID uint) bool {
	if user.Role == model.RoleAdmin || user.Role == model.RoleHR {
		return true
	}
	return user.Role == model.RoleIntern && user.InternID != nil && *user.InternID == internID
}

func (s *PermissionService) CanReviewArtifact(user model.User, internID uint) bool {
	return s.CanCreateMentorFeedback(user, internID)
}

func (s *PermissionService) CanCreateMentorReview(user model.User, internID uint) bool {
	return s.CanCreateMentorFeedback(user, internID)
}

func (s *PermissionService) CanCreateHRReview(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR
}

func (s *PermissionService) CanViewTalentPool(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR || user.Role == model.RoleRecruiter
}

func (s *PermissionService) CanDecideTalentPool(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR || user.Role == model.RoleRecruiter
}

func (s *PermissionService) CanCreateCalibration(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR
}

func (s *PermissionService) CanCommentCalibration(user model.User, internID uint) bool {
	if user.Role == model.RoleAdmin || user.Role == model.RoleHR || user.Role == model.RoleRecruiter {
		return true
	}
	return user.Role == model.RoleMentor && s.isMentorOf(user, internID)
}

func (s *PermissionService) CanViewFitAnalysis(user model.User, internID uint) bool {
	if user.Role == model.RoleAdmin || user.Role == model.RoleHR || user.Role == model.RoleRecruiter {
		return true
	}
	return false
}

func (s *PermissionService) CanViewHRDashboard(user model.User) bool {
	return user.Role == model.RoleAdmin || user.Role == model.RoleHR
}

func (s *PermissionService) CanResetDemo(user model.User) bool {
	return user.Role == model.RoleAdmin
}

func (s *PermissionService) FilterInternsForUser(user model.User, interns []InternDTO) []InternDTO {
	switch user.Role {
	case model.RoleAdmin, model.RoleHR, model.RoleRecruiter:
		return interns
	case model.RoleIntern:
		if user.InternID == nil {
			return []InternDTO{}
		}
		return filterInternDTOs(interns, func(item InternDTO) bool {
			return item.ID == *user.InternID
		})
	case model.RoleMentor:
		return filterInternDTOs(interns, func(item InternDTO) bool {
			return item.Mentor == user.Name || item.MentorName == user.Name
		})
	default:
		return []InternDTO{}
	}
}

func (s *PermissionService) isMentorOf(user model.User, internID uint) bool {
	intern, err := s.repo.GetIntern(internID)
	if err != nil {
		return false
	}
	return intern.MentorName == user.Name
}

func filterInternDTOs(items []InternDTO, keep func(InternDTO) bool) []InternDTO {
	result := []InternDTO{}
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}
