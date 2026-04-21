package model

import "time"

type Model struct {
	ID            string  `json:"id" gorm:"primaryKey;size:64"`
	ProviderID    string  `json:"provider_id" gorm:"size:32;not null;index"`
	DisplayName   string  `json:"display_name" gorm:"size:128"`
	Category      string  `json:"category" gorm:"size:32;not null;default:chat"`
	ContextWindow int     `json:"context_window" gorm:"not null"`
	MaxOutput     int     `json:"max_output" gorm:"not null"`
	InputPrice    float64 `json:"input_price" gorm:"type:decimal(10,6);not null"`
	OutputPrice   float64 `json:"output_price" gorm:"type:decimal(10,6);not null"`
	Capabilities  string  `json:"capabilities" gorm:"type:jsonb;not null;default:'{}'"`
	RPMLimit      int     `json:"rpm_limit" gorm:"default:500"`
	TPMLimit      int     `json:"tpm_limit" gorm:"default:500000"`
	QualityScore  float64 `json:"quality_score" gorm:"type:decimal(5,3);default:0.8"`
	Status        int16   `json:"status" gorm:"default:1"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Provider Provider `json:"provider" gorm:"foreignKey:ProviderID"`
}

func (Model) TableName() string { return "model" }
