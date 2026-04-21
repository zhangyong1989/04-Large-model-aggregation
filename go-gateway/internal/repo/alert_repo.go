package repo

import (
	"time"

	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type AlertRuleRepo struct {
	db *gorm.DB
}

func NewAlertRuleRepo(db *gorm.DB) *AlertRuleRepo {
	return &AlertRuleRepo{db: db}
}

func (r *AlertRuleRepo) Create(rule *model.AlertRule) error {
	return r.db.Create(rule).Error
}

func (r *AlertRuleRepo) Update(rule *model.AlertRule) error {
	return r.db.Save(rule).Error
}

func (r *AlertRuleRepo) Delete(id int64) error {
	return r.db.Delete(&model.AlertRule{}, id).Error
}

func (r *AlertRuleRepo) FindByID(id int64) (*model.AlertRule, error) {
	var rule model.AlertRule
	err := r.db.First(&rule, id).Error
	return &rule, err
}

func (r *AlertRuleRepo) List(page, pageSize int) ([]model.AlertRule, int64, error) {
	var rules []model.AlertRule
	var total int64
	r.db.Model(&model.AlertRule{}).Count(&total)
	err := r.db.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rules).Error
	return rules, total, err
}

func (r *AlertRuleRepo) ListEnabled() ([]model.AlertRule, error) {
	var rules []model.AlertRule
	err := r.db.Where("enabled = true").Find(&rules).Error
	return rules, err
}

func (r *AlertRuleRepo) ListByType(ruleType string) ([]model.AlertRule, error) {
	var rules []model.AlertRule
	err := r.db.Where("enabled = true AND type = ?", ruleType).Find(&rules).Error
	return rules, err
}

// AlertHistoryRepo 告警历史仓库
type AlertHistoryRepo struct {
	db *gorm.DB
}

func NewAlertHistoryRepo(db *gorm.DB) *AlertHistoryRepo {
	return &AlertHistoryRepo{db: db}
}

func (r *AlertHistoryRepo) Create(h *model.AlertHistory) error {
	return r.db.Create(h).Error
}

func (r *AlertHistoryRepo) List(page, pageSize int, severity, ruleType string, tenantID int64) ([]model.AlertHistory, int64, error) {
	var records []model.AlertHistory
	var total int64
	q := r.db.Model(&model.AlertHistory{})
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	if ruleType != "" {
		q = q.Where("type = ?", ruleType)
	}
	if tenantID > 0 {
		q = q.Where("tenant_id = ?", tenantID)
	}
	q.Count(&total)
	err := q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&records).Error
	return records, total, err
}

// LastTriggered returns the most recent alert history for a given rule
func (r *AlertHistoryRepo) LastTriggered(ruleID int64) (*model.AlertHistory, error) {
	var h model.AlertHistory
	err := r.db.Where("rule_id = ?", ruleID).Order("created_at DESC").First(&h).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &h, err
}

// CountSince counts alerts since a given time
func (r *AlertHistoryRepo) CountSince(since time.Time) (int64, error) {
	var count int64
	err := r.db.Model(&model.AlertHistory{}).Where("created_at >= ?", since).Count(&count).Error
	return count, err
}

// Resolve marks an alert as resolved
func (r *AlertHistoryRepo) Resolve(id int64) error {
	now := time.Now()
	return r.db.Model(&model.AlertHistory{}).Where("id = ?", id).
		Updates(map[string]interface{}{"resolved": true, "resolved_at": now}).Error
}
