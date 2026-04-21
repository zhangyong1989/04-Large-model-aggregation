package model

import "time"

// TenantBudget 租户预算配置
type TenantBudget struct {
	TenantID       int64     `json:"tenant_id" gorm:"primaryKey"`
	MonthlyLimit   float64   `json:"monthly_limit" gorm:"type:decimal(12,4);default:0"`
	DailyLimit     float64   `json:"daily_limit" gorm:"type:decimal(12,4);default:0"`
	PerRequestMax  float64   `json:"per_request_max" gorm:"type:decimal(8,4);default:0"`
	AlertThreshold float64   `json:"alert_threshold" gorm:"type:decimal(5,2);default:0.80"`
	ActionOnLimit  string    `json:"action_on_limit" gorm:"size:16;default:reject"`
	DegradeModel   string    `json:"degrade_model" gorm:"size:64"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (TenantBudget) TableName() string { return "tenant_budget" }

// BudgetAction 预算超限动作
type BudgetAction string

const (
	BudgetActionReject  BudgetAction = "reject"
	BudgetActionDegrade BudgetAction = "degrade"
	BudgetActionNotify  BudgetAction = "notify"
)
