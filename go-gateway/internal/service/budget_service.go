package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"llm-gateway/internal/middleware"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// BudgetService 预算管控服务
// 使用 Redis 实时跟踪租户花费，请求前预检查，请求后累加实际花费
type BudgetService struct {
	rdb        *redis.Client
	budgetRepo *repo.BudgetRepo
	logger     *zap.Logger
}

func NewBudgetService(rdb *redis.Client, budgetRepo *repo.BudgetRepo, logger *zap.Logger) *BudgetService {
	return &BudgetService{
		rdb:        rdb,
		budgetRepo: budgetRepo,
		logger:     logger,
	}
}

// BudgetCheckResult 预算检查结果
type BudgetCheckResult = middleware.BudgetCheckResult

// PreCheck 请求前预算预检查
// 估算本次请求成本，与月度/日预算限额对比
func (s *BudgetService) PreCheck(ctx context.Context, tenantID int64, estimatedCost float64) (*BudgetCheckResult, error) {
	budget, err := s.budgetRepo.GetByTenantID(tenantID)
	if err != nil {
		// 无预算配置 → 放行
		s.logger.Debug("no budget config, allowing request", zap.Int64("tenant_id", tenantID))
		return &BudgetCheckResult{Allowed: true}, nil
	}

	// 单次请求成本上限检查
	if budget.PerRequestMax > 0 && estimatedCost > budget.PerRequestMax {
		return &BudgetCheckResult{
			Allowed:      false,
			Action:       model.BudgetAction(budget.ActionOnLimit),
			DegradeModel: budget.DegradeModel,
			Reason:       fmt.Sprintf("estimated cost %.4f exceeds per-request limit %.4f", estimatedCost, budget.PerRequestMax),
		}, nil
	}

	// 月度预算检查
	if budget.MonthlyLimit > 0 {
		monthKey := budgetMonthKey(tenantID)
		currentCost, err := s.rdb.Get(ctx, monthKey).Float64()
		if err != nil && err != redis.Nil {
			s.logger.Warn("redis get monthly cost failed", zap.Error(err))
			// Redis 失败时放行（避免阻塞业务）
			return &BudgetCheckResult{Allowed: true}, nil
		}

		if currentCost+estimatedCost > budget.MonthlyLimit {
			action := model.BudgetAction(budget.ActionOnLimit)
			return &BudgetCheckResult{
				Allowed:      action == model.BudgetActionNotify,
				Action:       action,
				DegradeModel: budget.DegradeModel,
				Reason:       fmt.Sprintf("monthly budget exceeded: current=%.4f + estimated=%.4f > limit=%.4f", currentCost, estimatedCost, budget.MonthlyLimit),
			}, nil
		}

		// 告警阈值检查
		if budget.AlertThreshold > 0 && currentCost > budget.MonthlyLimit*budget.AlertThreshold {
			s.logger.Warn("tenant approaching monthly budget",
				zap.Int64("tenant_id", tenantID),
				zap.Float64("current", currentCost),
				zap.Float64("limit", budget.MonthlyLimit),
				zap.Float64("threshold", budget.AlertThreshold))
		}
	}

	// 日预算检查
	if budget.DailyLimit > 0 {
		dayKey := budgetDayKey(tenantID)
		currentDayCost, err := s.rdb.Get(ctx, dayKey).Float64()
		if err != nil && err != redis.Nil {
			return &BudgetCheckResult{Allowed: true}, nil
		}

		if currentDayCost+estimatedCost > budget.DailyLimit {
			action := model.BudgetAction(budget.ActionOnLimit)
			return &BudgetCheckResult{
				Allowed:      action == model.BudgetActionNotify,
				Action:       action,
				DegradeModel: budget.DegradeModel,
				Reason:       fmt.Sprintf("daily budget exceeded: current=%.4f + estimated=%.4f > limit=%.4f", currentDayCost, estimatedCost, budget.DailyLimit),
			}, nil
		}
	}

	return &BudgetCheckResult{Allowed: true}, nil
}

// PostRecord 请求完成后记录实际花费到 Redis
func (s *BudgetService) PostRecord(ctx context.Context, tenantID int64, actualCost float64) {
	if actualCost <= 0 {
		return
	}

	// 月度累计
	monthKey := budgetMonthKey(tenantID)
	if err := s.rdb.IncrByFloat(ctx, monthKey, actualCost).Err(); err != nil {
		s.logger.Error("redis incr monthly cost failed", zap.Error(err))
	}
	// 月底过期：设置 TTL 到当月结束 + 7 天
	s.rdb.ExpireNX(ctx, monthKey, monthTTL())

	// 日累计
	dayKey := budgetDayKey(tenantID)
	if err := s.rdb.IncrByFloat(ctx, dayKey, actualCost).Err(); err != nil {
		s.logger.Error("redis incr daily cost failed", zap.Error(err))
	}
	s.rdb.ExpireNX(ctx, dayKey, 25*time.Hour)
}

// GetCurrentMonthCost 获取租户当月累计花费
func (s *BudgetService) GetCurrentMonthCost(ctx context.Context, tenantID int64) (float64, error) {
	cost, err := s.rdb.Get(ctx, budgetMonthKey(tenantID)).Float64()
	if err == redis.Nil {
		return 0, nil
	}
	return cost, err
}

// Redis key 格式
func budgetMonthKey(tenantID int64) string {
	ym := time.Now().Format("2006-01")
	return fmt.Sprintf("budget:%d:%s", tenantID, ym)
}

func budgetDayKey(tenantID int64) string {
	day := time.Now().Format("2006-01-02")
	return fmt.Sprintf("budget:%d:%s", tenantID, day)
}

// monthTTL 返回到当月结束+7天的 TTL
func monthTTL() time.Duration {
	now := time.Now()
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	return time.Until(nextMonth) + 7*24*time.Hour
}
