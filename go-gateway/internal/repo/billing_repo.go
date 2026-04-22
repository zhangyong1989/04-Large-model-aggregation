package repo

import (
	"time"

	"llm-gateway/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BillingRepo struct {
	db *gorm.DB
}

func NewBillingRepo(db *gorm.DB) *BillingRepo {
	return &BillingRepo{db: db}
}

// UpsertMonthly 更新或插入月度账单汇总（原子增量更新）
func (r *BillingRepo) UpsertMonthly(record *model.BillingMonthly) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"},
			{Name: "year_month"},
			{Name: "model_id"},
			{Name: "provider_id"},
		},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"total_requests":      gorm.Expr("billing_monthly.total_requests + ?", record.TotalRequests),
			"total_input_tokens":  gorm.Expr("billing_monthly.total_input_tokens + ?", record.TotalInputTokens),
			"total_output_tokens": gorm.Expr("billing_monthly.total_output_tokens + ?", record.TotalOutputTokens),
			"total_cost":          gorm.Expr("billing_monthly.total_cost + ?", record.TotalCost),
			"total_revenue":       gorm.Expr("billing_monthly.total_revenue + ?", record.TotalRevenue),
			"profit":              gorm.Expr("billing_monthly.profit + ?", record.Profit),
			"updated_at":          gorm.Expr("NOW()"),
		}),
	}).Create(record).Error
}

// GetMonthly 查询租户某月账单汇总
func (r *BillingRepo) GetMonthly(tenantID int64, yearMonth string) ([]model.BillingMonthly, error) {
	var records []model.BillingMonthly
	err := r.db.Where("tenant_id = ? AND year_month = ?", tenantID, yearMonth).Find(&records).Error
	return records, err
}

// GetMonthlyTotal 查询租户某月总成本
func (r *BillingRepo) GetMonthlyTotal(tenantID int64, yearMonth string) (float64, error) {
	var total float64
	err := r.db.Model(&model.BillingMonthly{}).
		Where("tenant_id = ? AND year_month = ?", tenantID, yearMonth).
		Select("COALESCE(SUM(total_cost), 0)").Scan(&total).Error
	return total, err
}

// ListAll 查询所有账单（分页）
func (r *BillingRepo) ListAll(yearMonth string, page, pageSize int) ([]model.BillingMonthly, int64, error) {
	var records []model.BillingMonthly
	var total int64
	q := r.db.Model(&model.BillingMonthly{})
	if yearMonth != "" {
		q = q.Where("year_month = ?", yearMonth)
	}
	q.Count(&total)
	err := q.Order("updated_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error
	return records, total, err
}

// DashboardSummary 仪表板聚合数据
type DashboardSummary struct {
	TotalRequests     int64   `json:"total_requests"`
	TotalInputTokens  int64   `json:"total_input_tokens"`
	TotalOutputTokens int64   `json:"total_output_tokens"`
	TotalCost         float64 `json:"total_cost"`
	TotalRevenue      float64 `json:"total_revenue"`
	TotalProfit       float64 `json:"total_profit"`
}

func (r *BillingRepo) GetDashboardSummary(yearMonth string) (*DashboardSummary, error) {
	var s DashboardSummary
	err := r.db.Model(&model.BillingMonthly{}).
		Where("year_month = ?", yearMonth).
		Select(`COALESCE(SUM(total_requests), 0) as total_requests,
				COALESCE(SUM(total_input_tokens), 0) as total_input_tokens,
				COALESCE(SUM(total_output_tokens), 0) as total_output_tokens,
				COALESCE(SUM(total_cost), 0) as total_cost,
				COALESCE(SUM(total_revenue), 0) as total_revenue,
				COALESCE(SUM(profit), 0) as total_profit`).Scan(&s).Error
	return &s, err
}

// TopModels 按请求量排序的模型排名
type ModelUsage struct {
	ModelID       string  `json:"model_id"`
	ProviderID    string  `json:"provider_id"`
	TotalRequests int64   `json:"total_requests"`
	TotalCost     float64 `json:"total_cost"`
}

func (r *BillingRepo) GetTopModels(yearMonth string, limit int) ([]ModelUsage, error) {
	var results []ModelUsage
	err := r.db.Model(&model.BillingMonthly{}).
		Where("year_month = ?", yearMonth).
		Select("model_id, provider_id, SUM(total_requests) as total_requests, SUM(total_cost) as total_cost").
		Group("model_id, provider_id").
		Order("total_requests DESC").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

// DailyTrend 按日统计趋势（最近 N 天）
type DailyTrend struct {
	Date          string  `json:"date"`
	TotalRequests int64   `json:"total_requests"`
	TotalCost     float64 `json:"total_cost"`
	TotalTokens   int64   `json:"total_tokens"`
}

func (r *BillingRepo) GetDailyTrend(days int) ([]DailyTrend, error) {
	var results []DailyTrend
	err := r.db.Model(&model.BillingMonthly{}).
		Select(`TO_CHAR(updated_at, 'YYYY-MM-DD') as date,
				SUM(total_requests) as total_requests,
				SUM(total_cost) as total_cost,
				SUM(total_input_tokens + total_output_tokens) as total_tokens`).
		Where("updated_at >= NOW() - INTERVAL '1 day' * ?", days).
		Group("TO_CHAR(updated_at, 'YYYY-MM-DD')").
		Order("date ASC").
		Scan(&results).Error
	return results, err
}

// GetPreviousMonthSummary returns summary for last month for trend comparison
func (r *BillingRepo) GetPreviousMonthSummary(yearMonth string) (*DashboardSummary, error) {
	// Parse current month and go back one month
	t, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return nil, err
	}
	prevMonth := t.AddDate(0, -1, 0).Format("2006-01")
	return r.GetDashboardSummary(prevMonth)
}
