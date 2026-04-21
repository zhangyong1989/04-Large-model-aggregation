package model

import "time"

type ApiKey struct {
	ID           int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID     int64      `json:"tenant_id" gorm:"not null;index"`
	KeyHash      string     `json:"-" gorm:"size:64;uniqueIndex;not null"`
	KeyPrefix    string     `json:"key_prefix" gorm:"size:10;not null"`
	Name         string     `json:"name" gorm:"size:128"`
	RateLimitRPM int        `json:"rate_limit_rpm" gorm:"default:60"`
	AllowedModels *string   `json:"allowed_models" gorm:"type:jsonb"`
	Status       int16      `json:"status" gorm:"default:1"`
	LastUsedAt   *time.Time `json:"last_used_at"`
	ExpiresAt    *time.Time `json:"expires_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (ApiKey) TableName() string { return "api_key" }
