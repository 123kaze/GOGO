package model

import "time"

type AuditLog struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	UserID    uint   `gorm:"index" json:"userId"`
	Action    string `gorm:"index;not null" json:"action"`
	Target    string `gorm:"index" json:"target"`
	Detail    string `gorm:"type:text" json:"detail"`
	IP        string `json:"ip"`
	UserAgent string `gorm:"type:text" json:"userAgent"`
	CreatedAt time.Time
}
