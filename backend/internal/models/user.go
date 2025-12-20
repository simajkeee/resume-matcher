package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	Name       string         `json:"name"`
	Email      string         `gorm:"uniqueIndex" json:"email"`
	Password   string         `json:"-"` // Don't expose password in JSON
	Provider   string         `json:"provider"`
	ProviderID string         `json:"provider_id"`
	AvatarURL  string         `json:"avatar_url"`
}
