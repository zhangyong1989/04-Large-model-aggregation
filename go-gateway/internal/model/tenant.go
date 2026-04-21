package model

import "time"

type Tenant struct {
	ID            int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name          string    `json:"name" gorm:"size:128;not null"`
	Email         string    `json:"email" gorm:"size:256"`
	Status        int16     `json:"status" gorm:"default:1"`
	Tier          string    `json:"tier" gorm:"size:16;default:free"`
	MonthlyBudget float64   `json:"monthly_budget" gorm:"type:decimal(12,4);default:0"`
	DailyBudget   float64   `json:"daily_budget" gorm:"type:decimal(12,4);default:0"`
	PerReqMax     float64   `json:"per_req_max" gorm:"type:decimal(8,4);default:1.0"`
	RateLimitRPM  int       `json:"rate_limit_rpm" gorm:"default:60"`
	RouteStrategy string    `json:"route_strategy" gorm:"size:16;default:balanced"`
	AllowedModels *string   `json:"allowed_models" gorm:"type:jsonb"`
	Metadata      *string   `json:"metadata" gorm:"type:jsonb"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Tenant) TableName() string { return "tenant" }
