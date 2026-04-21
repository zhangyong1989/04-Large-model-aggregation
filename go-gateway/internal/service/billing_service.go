package service

import (
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// BillingService 计费服务
// 负责计算请求费用、构建计费记录、异步更新月度账单
type BillingService struct {
	billingRepo *repo.BillingRepo
	modelRepo   *repo.ModelRepo
	logger      *zap.Logger
	markupRate  float64 // 加价倍率 (revenue = cost * markupRate)
}

func NewBillingService(billingRepo *repo.BillingRepo, modelRepo *repo.ModelRepo, logger *zap.Logger, markupRate float64) *BillingService {
	if markupRate <= 0 {
		markupRate = 1.5 // 默认 50% 加价
	}
	return &BillingService{
		billingRepo: billingRepo,
		modelRepo:   modelRepo,
		logger:      logger,
		markupRate:  markupRate,
	}
}

// CostResult 费用计算结果
type CostResult struct {
	Cost    float64 // 成本 (供应商价格)
	Revenue float64 // 收入 (向租户收取)
}

// CalculateCost 根据模型定价计算请求费用
// 价格单位: 元/1K tokens (与 model 表中的 input_price/output_price 一致)
func (s *BillingService) CalculateCost(modelID string, inputTokens, outputTokens int) *CostResult {
	m, err := s.modelRepo.FindByModelID(modelID)
	if err != nil {
		s.logger.Debug("model not found for billing, using zero cost",
			zap.String("model_id", modelID), zap.Error(err))
		return &CostResult{}
	}

	cost := float64(inputTokens)/1000.0*m.InputPrice +
		float64(outputTokens)/1000.0*m.OutputPrice
	revenue := cost * s.markupRate

	return &CostResult{Cost: cost, Revenue: revenue}
}

// EstimateCost 预估请求成本 (用于预算预检查)
// 基于 input tokens 和预估的 output tokens (max_tokens 或默认 500)
func (s *BillingService) EstimateCost(modelID string, inputTokens int, maxOutputTokens int) float64 {
	m, err := s.modelRepo.FindByModelID(modelID)
	if err != nil {
		return 0
	}

	if maxOutputTokens <= 0 {
		maxOutputTokens = 500 // 默认预估
	}

	return float64(inputTokens)/1000.0*m.InputPrice +
		float64(maxOutputTokens)/1000.0*m.OutputPrice
}

// AsyncRecordBilling 异步更新月度账单汇总
func (s *BillingService) AsyncRecordBilling(tenantID int64, providerID, modelID string, inputTokens, outputTokens int, cost, revenue float64) {
	go func() {
		yearMonth := time.Now().Format("2006-01")
		record := &model.BillingMonthly{
			TenantID:          tenantID,
			YearMonth:         yearMonth,
			ModelID:           modelID,
			ProviderID:        providerID,
			TotalRequests:     1,
			TotalInputTokens:  int64(inputTokens),
			TotalOutputTokens: int64(outputTokens),
			TotalCost:         cost,
			TotalRevenue:      revenue,
			Profit:            revenue - cost,
			UpdatedAt:         time.Now(),
		}

		if err := s.billingRepo.UpsertMonthly(record); err != nil {
			s.logger.Error("async billing record failed",
				zap.Int64("tenant_id", tenantID),
				zap.String("model_id", modelID),
				zap.Error(err))
		}
	}()
}
