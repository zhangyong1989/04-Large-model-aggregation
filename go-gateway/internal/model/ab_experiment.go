package model

import "time"

// ABExperiment A/B 实验
type ABExperiment struct {
	ID            int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name          string     `json:"name" gorm:"size:128;uniqueIndex;not null"`
	Description   string     `json:"description" gorm:"type:text"`
	Status        string     `json:"status" gorm:"size:16;default:draft"` // draft, running, paused, completed
	Variants      string     `json:"variants" gorm:"type:jsonb;default:'{}'"`
	TenantID      int64      `json:"tenant_id" gorm:"default:0"`
	ModelFilter   string     `json:"model_filter" gorm:"size:64"`
	StartAt       *time.Time `json:"start_at"`
	EndAt         *time.Time `json:"end_at"`
	TotalRequests int64      `json:"total_requests" gorm:"default:0"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (ABExperiment) TableName() string { return "ab_experiment" }

// ABExperimentStatus 实验状态常量
const (
	ABStatusDraft     = "draft"
	ABStatusRunning   = "running"
	ABStatusPaused    = "paused"
	ABStatusCompleted = "completed"
)

// ABExperimentResult A/B 实验结果
type ABExperimentResult struct {
	ID            int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	ExperimentID  int64     `json:"experiment_id" gorm:"not null"`
	VariantModel  string    `json:"variant_model" gorm:"size:64;not null"`
	RequestCount  int64     `json:"request_count" gorm:"default:0"`
	TotalTokens   int64     `json:"total_tokens" gorm:"default:0"`
	TotalCost     float64   `json:"total_cost" gorm:"type:decimal(12,4);default:0"`
	TotalLatencyMs int64    `json:"total_latency_ms" gorm:"default:0"`
	ErrorCount    int64     `json:"error_count" gorm:"default:0"`
	AvgLatencyMs  float64   `json:"avg_latency_ms" gorm:"type:decimal(10,2);default:0"`
	P95LatencyMs  float64   `json:"p95_latency_ms" gorm:"type:decimal(10,2);default:0"`
	AvgTokens     float64   `json:"avg_tokens" gorm:"type:decimal(10,2);default:0"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (ABExperimentResult) TableName() string { return "ab_experiment_result" }
