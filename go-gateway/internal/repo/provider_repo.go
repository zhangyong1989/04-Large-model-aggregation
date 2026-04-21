package repo

import (
	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type ProviderRepo struct {
	db *gorm.DB
}

func NewProviderRepo(db *gorm.DB) *ProviderRepo {
	return &ProviderRepo{db: db}
}

func (r *ProviderRepo) FindByID(id string) (*model.Provider, error) {
	var p model.Provider
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProviderRepo) FindByName(name string) (*model.Provider, error) {
	var p model.Provider
	if err := r.db.Where("name = ? AND status = 1", name).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProviderRepo) ListActive() ([]model.Provider, error) {
	var providers []model.Provider
	err := r.db.Where("status = 1").Find(&providers).Error
	return providers, err
}

func (r *ProviderRepo) ListAll() ([]model.Provider, error) {
	var providers []model.Provider
	err := r.db.Find(&providers).Error
	return providers, err
}

func (r *ProviderRepo) Create(p *model.Provider) error {
	return r.db.Create(p).Error
}

func (r *ProviderRepo) UpdateStatus(id string, status int16) error {
	return r.db.Model(&model.Provider{}).Where("id = ?", id).Update("status", status).Error
}
