package repo

import (
	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type ApiKeyRepo struct {
	db *gorm.DB
}

func NewApiKeyRepo(db *gorm.DB) *ApiKeyRepo {
	return &ApiKeyRepo{db: db}
}

func (r *ApiKeyRepo) FindByHash(hash string) (*model.ApiKey, error) {
	var key model.ApiKey
	if err := r.db.Where("key_hash = ?", hash).First(&key).Error; err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *ApiKeyRepo) FindByID(id int64) (*model.ApiKey, error) {
	var key model.ApiKey
	if err := r.db.First(&key, id).Error; err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *ApiKeyRepo) ListByTenant(tenantID int64) ([]model.ApiKey, error) {
	var keys []model.ApiKey
	err := r.db.Where("tenant_id = ?", tenantID).Find(&keys).Error
	return keys, err
}

func (r *ApiKeyRepo) Create(key *model.ApiKey) error {
	return r.db.Create(key).Error
}

func (r *ApiKeyRepo) Revoke(id int64, tenantID int64) error {
	return r.db.Model(&model.ApiKey{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Update("status", 0).Error
}
