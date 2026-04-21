package repo

import (
	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type TenantRepo struct {
	db *gorm.DB
}

func NewTenantRepo(db *gorm.DB) *TenantRepo {
	return &TenantRepo{db: db}
}

func (r *TenantRepo) FindByID(id int64) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TenantRepo) List(page, pageSize int) ([]model.Tenant, int64, error) {
	var tenants []model.Tenant
	var total int64
	r.db.Model(&model.Tenant{}).Count(&total)
	err := r.db.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&tenants).Error
	return tenants, total, err
}

func (r *TenantRepo) Create(t *model.Tenant) error {
	return r.db.Create(t).Error
}

func (r *TenantRepo) Update(t *model.Tenant) error {
	return r.db.Save(t).Error
}
