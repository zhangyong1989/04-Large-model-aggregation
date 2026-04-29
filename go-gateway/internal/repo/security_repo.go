package repo

import (
	"gorm.io/gorm"

	"llm-gateway/internal/model"
)

// IPRuleRepo IP 规则仓库
type IPRuleRepo struct {
	db *gorm.DB
}

func NewIPRuleRepo(db *gorm.DB) *IPRuleRepo {
	return &IPRuleRepo{db: db}
}

func (r *IPRuleRepo) ListEnabled() ([]model.IPRule, error) {
	var list []model.IPRule
	if err := r.db.Where("enabled = TRUE AND (expires_at IS NULL OR expires_at > NOW())").
		Order("rule_type ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *IPRuleRepo) List(tenantID *int64) ([]model.IPRule, error) {
	var list []model.IPRule
	q := r.db.Model(&model.IPRule{})
	if tenantID != nil {
		q = q.Where("tenant_id = ? OR tenant_id IS NULL", *tenantID)
	}
	if err := q.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *IPRuleRepo) Create(rule *model.IPRule) error {
	return r.db.Create(rule).Error
}

func (r *IPRuleRepo) Update(rule *model.IPRule) error {
	return r.db.Save(rule).Error
}

func (r *IPRuleRepo) FindByID(id int64) (*model.IPRule, error) {
	var rule model.IPRule
	if err := r.db.First(&rule, id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *IPRuleRepo) Delete(id int64) error {
	return r.db.Delete(&model.IPRule{}, id).Error
}

func (r *IPRuleRepo) IncrementHitCount(id int64) {
	r.db.Model(&model.IPRule{}).Where("id = ?", id).
		UpdateColumn("hit_count", gorm.Expr("hit_count + 1"))
}

// PromptGuardRuleRepo Prompt 检测规则仓库
type PromptGuardRuleRepo struct {
	db *gorm.DB
}

func NewPromptGuardRuleRepo(db *gorm.DB) *PromptGuardRuleRepo {
	return &PromptGuardRuleRepo{db: db}
}

func (r *PromptGuardRuleRepo) ListEnabled() ([]model.PromptGuardRule, error) {
	var list []model.PromptGuardRule
	if err := r.db.Where("enabled = TRUE").Order("score DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PromptGuardRuleRepo) List() ([]model.PromptGuardRule, error) {
	var list []model.PromptGuardRule
	if err := r.db.Order("is_builtin DESC, created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PromptGuardRuleRepo) Create(rule *model.PromptGuardRule) error {
	return r.db.Create(rule).Error
}

func (r *PromptGuardRuleRepo) Update(rule *model.PromptGuardRule) error {
	return r.db.Save(rule).Error
}

func (r *PromptGuardRuleRepo) FindByID(id int64) (*model.PromptGuardRule, error) {
	var rule model.PromptGuardRule
	if err := r.db.First(&rule, id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *PromptGuardRuleRepo) Delete(id int64) error {
	return r.db.Where("id = ? AND is_builtin = FALSE", id).Delete(&model.PromptGuardRule{}).Error
}

func (r *PromptGuardRuleRepo) IncrementHitCount(id int64) {
	r.db.Model(&model.PromptGuardRule{}).Where("id = ?", id).
		UpdateColumn("hit_count", gorm.Expr("hit_count + 1"))
}

// PromptGuardLogRepo Prompt 检测日志仓库
type PromptGuardLogRepo struct {
	db *gorm.DB
}

func NewPromptGuardLogRepo(db *gorm.DB) *PromptGuardLogRepo {
	return &PromptGuardLogRepo{db: db}
}

func (r *PromptGuardLogRepo) Create(log *model.PromptGuardLog) error {
	return r.db.Create(log).Error
}

func (r *PromptGuardLogRepo) List(page, pageSize int, category string, tenantID *int64) ([]model.PromptGuardLog, int64, error) {
	var list []model.PromptGuardLog
	var total int64

	q := r.db.Model(&model.PromptGuardLog{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if tenantID != nil {
		q = q.Where("tenant_id = ?", *tenantID)
	}
	q.Count(&total)

	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Stats 统计
func (r *PromptGuardLogRepo) Stats() (map[string]int64, error) {
	type result struct {
		Category string
		Count    int64
	}
	var results []result
	if err := r.db.Model(&model.PromptGuardLog{}).
		Select("category, COUNT(*) as count").
		Group("category").Find(&results).Error; err != nil {
		return nil, err
	}
	stats := make(map[string]int64)
	for _, r := range results {
		stats[r.Category] = r.Count
	}
	return stats, nil
}
