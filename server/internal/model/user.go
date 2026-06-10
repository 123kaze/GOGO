package model

import "time"

const (
	RoleIntern    = "intern"
	RoleMentor    = "mentor"
	RoleHR        = "hr"
	RoleRecruiter = "recruiter"
	RoleAdmin     = "admin"

	UserStatusActive   = "active"
	UserStatusPending  = "pending"
	UserStatusDisabled = "disabled"
)

type User struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	Name         string `gorm:"not null" json:"name"`
	Email        string `gorm:"uniqueIndex;not null" json:"email"`
	Role         string `gorm:"index;not null" json:"role"`
	Department   string `json:"department"`
	Position     string `json:"position"`
	InternID     *uint  `gorm:"index" json:"internId,omitempty"`
	MentorID     *uint  `gorm:"index" json:"mentorId,omitempty"`
	PasswordHash string `gorm:"type:text" json:"-"`
	AvatarURL    string `gorm:"type:text" json:"avatarUrl"`
	Status       string `gorm:"index;not null" json:"status"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
