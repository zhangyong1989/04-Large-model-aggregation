package model

import "time"

type Provider struct {
	ID           string    `json:"id" gorm:"primaryKey;size:32"`
	Name         string    `json:"name" gorm:"size:64;not null"`
	BaseURL      string    `json:"base_url" gorm:"size:512;not null"`
	AuthConfig   string    `json:"auth_config" gorm:"type:jsonb;not null"`
	ExtraHeaders *string   `json:"extra_headers" gorm:"type:jsonb"`
	OpenAICompat bool      `json:"openai_compat" gorm:"column:openai_compat"`
	Priority     int       `json:"priority" gorm:"default:100"`
	Status       int16     `json:"status" gorm:"default:1"`
	HealthStatus string    `json:"health_status" gorm:"size:16;default:healthy"`
	LastCheckAt  *time.Time `json:"last_check_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Provider) TableName() string { return "provider" }
