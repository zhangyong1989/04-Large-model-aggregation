package model

import "time"

// BillingMonthly 月度账单汇总
type BillingMonthly struct {
	TenantID          int64     `json:"tenant_id" gorm:"primaryKey"`
	YearMonth         string    `json:"year_month" gorm:"primaryKey;size:7"`
	ModelID           string    `json:"model_id" gorm:"primaryKey;size:64"`
	ProviderID        string    `json:"provider_id" gorm:"primaryKey;size:32"`
	TotalRequests     int64     `json:"total_requests" gorm:"default:0"`
	TotalInputTokens  int64     `json:"total_input_tokens" gorm:"default:0"`
	TotalOutputTokens int64     `json:"total_output_tokens" gorm:"default:0"`
	TotalCost         float64   `json:"total_cost" gorm:"type:decimal(12,4);default:0"`
	TotalRevenue      float64   `json:"total_revenue" gorm:"type:decimal(12,4);default:0"`
	Profit            float64   `json:"profit" gorm:"type:decimal(12,4);default:0"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (BillingMonthly) TableName() string { return "billing_monthly" }
