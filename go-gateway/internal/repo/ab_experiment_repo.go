package repo

import (
	"gorm.io/gorm"

	"llm-gateway/internal/model"
)

type ABExperimentRepo struct {
	db *gorm.DB
}

func NewABExperimentRepo(db *gorm.DB) *ABExperimentRepo {
	return &ABExperimentRepo{db: db}
}

func (r *ABExperimentRepo) Create(exp *model.ABExperiment) error {
	return r.db.Create(exp).Error
}

func (r *ABExperimentRepo) GetByID(id int64) (*model.ABExperiment, error) {
	var exp model.ABExperiment
	if err := r.db.First(&exp, id).Error; err != nil {
		return nil, err
	}
	return &exp, nil
}

func (r *ABExperimentRepo) Update(exp *model.ABExperiment) error {
	return r.db.Save(exp).Error
}

func (r *ABExperimentRepo) Delete(id int64) error {
	return r.db.Delete(&model.ABExperiment{}, id).Error
}

func (r *ABExperimentRepo) List(status string) ([]model.ABExperiment, error) {
	var list []model.ABExperiment
	q := r.db.Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListRunning 获取所有运行中的实验
func (r *ABExperimentRepo) ListRunning() ([]model.ABExperiment, error) {
	return r.List(model.ABStatusRunning)
}

// IncrementRequests 增加总请求数
func (r *ABExperimentRepo) IncrementRequests(id int64) error {
	return r.db.Model(&model.ABExperiment{}).Where("id = ?", id).
		UpdateColumn("total_requests", gorm.Expr("total_requests + 1")).Error
}

type ABResultRepo struct {
	db *gorm.DB
}

func NewABResultRepo(db *gorm.DB) *ABResultRepo {
	return &ABResultRepo{db: db}
}

// Upsert 更新或创建实验结果
func (r *ABResultRepo) Upsert(expID int64, variantModel string, tokens int, cost float64, latencyMs int64, isError bool) error {
	var result model.ABExperimentResult
	err := r.db.Where("experiment_id = ? AND variant_model = ?", expID, variantModel).First(&result).Error

	errCount := 0
	if isError {
		errCount = 1
	}

	if err == gorm.ErrRecordNotFound {
		result = model.ABExperimentResult{
			ExperimentID:   expID,
			VariantModel:   variantModel,
			RequestCount:   1,
			TotalTokens:    int64(tokens),
			TotalCost:      cost,
			TotalLatencyMs: latencyMs,
			ErrorCount:     int64(errCount),
		}
		if result.RequestCount > 0 {
			result.AvgLatencyMs = float64(latencyMs)
			result.AvgTokens = float64(tokens)
		}
		return r.db.Create(&result).Error
	}
	if err != nil {
		return err
	}

	// 增量更新
	return r.db.Model(&result).Updates(map[string]interface{}{
		"request_count":    gorm.Expr("request_count + 1"),
		"total_tokens":     gorm.Expr("total_tokens + ?", tokens),
		"total_cost":       gorm.Expr("total_cost + ?", cost),
		"total_latency_ms": gorm.Expr("total_latency_ms + ?", latencyMs),
		"error_count":      gorm.Expr("error_count + ?", errCount),
		"avg_latency_ms":   gorm.Expr("ROUND((total_latency_ms + ?) * 1.0 / (request_count + 1), 2)", latencyMs),
		"avg_tokens":       gorm.Expr("ROUND((total_tokens + ?) * 1.0 / (request_count + 1), 2)", tokens),
	}).Error
}

// ListByExperiment 获取实验结果
func (r *ABResultRepo) ListByExperiment(expID int64) ([]model.ABExperimentResult, error) {
	var list []model.ABExperimentResult
	if err := r.db.Where("experiment_id = ?", expID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
