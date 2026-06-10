package model

import "time"

type AuthIdentity struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	UserID         uint   `gorm:"index;not null" json:"userId"`
	Provider       string `gorm:"uniqueIndex:idx_provider_user;index;not null" json:"provider"`
	ProviderUserID string `gorm:"uniqueIndex:idx_provider_user;not null" json:"providerUserId"`
	ProviderLogin  string `json:"providerLogin"`
	ProviderEmail  string `json:"providerEmail"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
