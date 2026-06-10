package db

import (
	"intern-energy-station/server/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type demoUserSeed struct {
	Name       string
	Email      string
	Role       string
	Department string
	Position   string
	InternID   *uint
	MentorID   *uint
}

func SeedUsers(database *gorm.DB) error {
	var count int64
	if err := database.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}

	firstInternID := uint(1)
	firstMentorID := uint(1)
	seeds := []demoUserSeed{
		{Name: "陈知予", Email: "intern@example.com", Role: model.RoleIntern, Department: "业务增长部", Position: "研发实习生", InternID: &firstInternID},
		{Name: "王导师", Email: "mentor@example.com", Role: model.RoleMentor, Department: "业务增长部", Position: "带教导师", MentorID: &firstMentorID},
		{Name: "HRBP 许晴", Email: "hr@example.com", Role: model.RoleHR, Department: "人力资源部", Position: "HRBP"},
		{Name: "招聘同学 林嘉", Email: "recruiter@example.com", Role: model.RoleRecruiter, Department: "招聘交付部", Position: "校园招聘"},
		{Name: "管理员", Email: "admin@example.com", Role: model.RoleAdmin, Department: "组织发展部", Position: "系统管理员"},
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("demo123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	for _, seed := range seeds {
		var user model.User
		err := database.Where("email = ?", seed.Email).First(&user).Error
		if err == nil {
			user.Name = seed.Name
			user.Role = seed.Role
			user.Department = seed.Department
			user.Position = seed.Position
			user.InternID = seed.InternID
			user.MentorID = seed.MentorID
			user.Status = model.UserStatusActive
			if user.PasswordHash == "" {
				user.PasswordHash = string(passwordHash)
			}
			if saveErr := database.Save(&user).Error; saveErr != nil {
				return saveErr
			}
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}
		user = model.User{
			Name:         seed.Name,
			Email:        seed.Email,
			Role:         seed.Role,
			Department:   seed.Department,
			Position:     seed.Position,
			InternID:     seed.InternID,
			MentorID:     seed.MentorID,
			PasswordHash: string(passwordHash),
			Status:       model.UserStatusActive,
		}
		if err := database.Create(&user).Error; err != nil {
			return err
		}
		identity := model.AuthIdentity{
			UserID:         user.ID,
			Provider:       "password",
			ProviderUserID: user.Email,
			ProviderLogin:  user.Email,
			ProviderEmail:  user.Email,
		}
		if err := database.Create(&identity).Error; err != nil {
			return err
		}
	}
	return nil
}
