package repo

import (
	"time"

	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type LogRepo struct {
	db *gorm.DB
}

func NewLogRepo(db *gorm.DB) *LogRepo {
	return &LogRepo{db: db}
}

func (r *LogRepo) Create(log *model.RequestLog) error {
	return r.db.Create(log).Error
}

// AsyncCreate 在 goroutine 中异步写入请求日志
func (r *LogRepo) AsyncCreate(log *model.RequestLog) {
	go func() {
		_ = r.db.Create(log).Error
	}()
}

// UsageRecord 用量明细查询结果
type UsageRecord struct {
	ID             string    `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	ModelRequested string    `json:"model_requested"`
	ModelActual    string    `json:"model_actual"`
	ProviderID     string    `json:"provider_id"`
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	Cost           float64   `json:"cost"`
	Revenue        float64   `json:"revenue"`
	TotalLatencyMs int       `json:"total_latency_ms"`
	StatusCode     int       `json:"status_code"`
	IsFallback     bool      `json:"is_fallback"`
	CreatedAt      time.Time `json:"created_at"`
}

// ListUsage 查询用量明细（分页 + 筛选）
func (r *LogRepo) ListUsage(tenantID int64, modelID string, start, end time.Time, page, pageSize int) ([]UsageRecord, int64, error) {
	var records []UsageRecord
	var total int64

	q := r.db.Model(&model.RequestLog{})
	if tenantID > 0 {
		q = q.Where("tenant_id = ?", tenantID)
	}
	if modelID != "" {
		q = q.Where("model_actual = ?", modelID)
	}
	if !start.IsZero() {
		q = q.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		q = q.Where("created_at <= ?", end)
	}

	q.Count(&total)
	err := q.Select("id, tenant_id, model_requested, model_actual, provider_id, input_tokens, output_tokens, cost, revenue, total_latency_ms, status_code, is_fallback, created_at").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&records).Error
	return records, total, err
}

// GetDailyCost 获取指定日期的平台总成本
func (r *LogRepo) GetDailyCost(date string) (float64, error) {
	var cost float64
	err := r.db.Model(&model.RequestLog{}).
		Where("DATE(created_at) = ?", date).
		Select("COALESCE(SUM(cost), 0)").Scan(&cost).Error
	return cost, err
}

// GetAvgDailyCost 获取过去 N 天的日均成本
func (r *LogRepo) GetAvgDailyCost(days int) (float64, error) {
	var avg float64
	err := r.db.Model(&model.RequestLog{}).
		Where("created_at >= NOW() - INTERVAL '1 day' * ?", days).
		Select("COALESCE(SUM(cost), 0) / GREATEST(?, 1)", days).Scan(&avg).Error
	return avg, err
}

// GetErrorStats 获取指定时间段内的总请求数和错误数
func (r *LogRepo) GetErrorStats(since time.Time) (total int64, errors int64, err error) {
	err = r.db.Model(&model.RequestLog{}).
		Where("created_at >= ?", since).
		Count(&total).Error
	if err != nil {
		return
	}
	err = r.db.Model(&model.RequestLog{}).
		Where("created_at >= ? AND status_code >= 400", since).
		Count(&errors).Error
	return
}

// GetP95Latency 获取指定时间段内的 P95 延迟 (秒)
func (r *LogRepo) GetP95Latency(since time.Time) (float64, error) {
	var p95 float64
	err := r.db.Model(&model.RequestLog{}).
		Where("created_at >= ? AND total_latency_ms > 0", since).
		Select("COALESCE(PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY total_latency_ms), 0) / 1000.0").
		Scan(&p95).Error
	return p95, err
}
