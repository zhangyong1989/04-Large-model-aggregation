package repo

import (
	"llm-gateway/internal/model"

	"gorm.io/gorm"
)

type ModelRepo struct {
	db *gorm.DB
}

func NewModelRepo(db *gorm.DB) *ModelRepo {
	return &ModelRepo{db: db}
}

func (r *ModelRepo) FindByModelID(modelID string) (*model.Model, error) {
	var m model.Model
	if err := r.db.Where("id = ? AND status = 1", modelID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ModelRepo) FindByProviderID(providerID string) ([]model.Model, error) {
	var models []model.Model
	err := r.db.Where("provider_id = ? AND status = 1", providerID).Find(&models).Error
	return models, err
}

func (r *ModelRepo) ListAll() ([]model.Model, error) {
	var models []model.Model
	err := r.db.Where("status = 1").Find(&models).Error
	return models, err
}

func (r *ModelRepo) ListAllWithStatus() ([]model.Model, error) {
	var models []model.Model
	err := r.db.Find(&models).Error
	return models, err
}

func (r *ModelRepo) Create(m *model.Model) error {
	return r.db.Create(m).Error
}

func (r *ModelRepo) Update(m *model.Model) error {
	return r.db.Save(m).Error
}
