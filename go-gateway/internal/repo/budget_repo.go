package repo

import (
	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type BudgetRepo struct {
	db *gorm.DB
}

func NewBudgetRepo(db *gorm.DB) *BudgetRepo {
	return &BudgetRepo{db: db}
}

// GetByTenantID 获取租户预算配置
func (r *BudgetRepo) GetByTenantID(tenantID int64) (*model.TenantBudget, error) {
	var budget model.TenantBudget
	if err := r.db.Where("tenant_id = ?", tenantID).First(&budget).Error; err != nil {
		return nil, err
	}
	return &budget, nil
}

// Upsert 创建或更新租户预算
func (r *BudgetRepo) Upsert(budget *model.TenantBudget) error {
	return r.db.Save(budget).Error
}
