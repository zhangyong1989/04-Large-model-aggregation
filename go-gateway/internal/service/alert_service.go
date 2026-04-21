package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// AlertService 告警评估服务
// 定时评估启用的告警规则，触发后记录历史并发送通知
type AlertService struct {
	ruleRepo    *repo.AlertRuleRepo
	historyRepo *repo.AlertHistoryRepo
	billingRepo *repo.BillingRepo
	logRepo     *repo.LogRepo
	budgetRepo  *repo.BudgetRepo
	tenantRepo  *repo.TenantRepo
	logger      *zap.Logger

	// 静默缓存: ruleID -> lastTriggeredAt
	silenceCache map[int64]time.Time
	silenceMu    sync.RWMutex

	cancel context.CancelFunc
}

func NewAlertService(
	ruleRepo *repo.AlertRuleRepo,
	historyRepo *repo.AlertHistoryRepo,
	billingRepo *repo.BillingRepo,
	logRepo *repo.LogRepo,
	budgetRepo *repo.BudgetRepo,
	tenantRepo *repo.TenantRepo,
	logger *zap.Logger,
) *AlertService {
	return &AlertService{
		ruleRepo:     ruleRepo,
		historyRepo:  historyRepo,
		billingRepo:  billingRepo,
		logRepo:      logRepo,
		budgetRepo:   budgetRepo,
		tenantRepo:   tenantRepo,
		logger:       logger,
		silenceCache: make(map[int64]time.Time),
	}
}

// Start 启动后台定时评估 (每 intervalSec 秒评估一次)
func (s *AlertService) Start(ctx context.Context, intervalSec int) {
	ctx, s.cancel = context.WithCancel(ctx)
	if intervalSec <= 0 {
		intervalSec = 60
	}

	go func() {
		ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
		defer ticker.Stop()

		s.logger.Info("alert evaluator started", zap.Int("interval_sec", intervalSec))
		for {
			select {
			case <-ctx.Done():
				s.logger.Info("alert evaluator stopped")
				return
			case <-ticker.C:
				s.evaluate()
			}
		}
	}()
}

// Stop 停止后台评估
func (s *AlertService) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

// evaluate 评估所有启用的规则
func (s *AlertService) evaluate() {
	rules, err := s.ruleRepo.ListEnabled()
	if err != nil {
		s.logger.Error("load alert rules failed", zap.Error(err))
		return
	}

	for _, rule := range rules {
		if s.isSilenced(rule.ID, rule.SilenceSeconds) {
			continue
		}
		s.evaluateRule(rule)
	}
}

// evaluateRule 评估单条规则
func (s *AlertService) evaluateRule(rule model.AlertRule) {
	var condition map[string]interface{}
	if err := json.Unmarshal([]byte(rule.Condition), &condition); err != nil {
		s.logger.Warn("parse rule condition failed", zap.Int64("rule_id", rule.ID), zap.Error(err))
		return
	}

	var triggered bool
	var triggeredValue, thresholdValue float64
	var details map[string]interface{}

	switch rule.Type {
	case model.AlertTypeBudgetThreshold, model.AlertTypeBudgetExceeded:
		triggered, triggeredValue, thresholdValue, details = s.evalBudget(rule, condition)
	case model.AlertTypeDailySpike:
		triggered, triggeredValue, thresholdValue, details = s.evalDailySpike(rule, condition)
	case model.AlertTypePlatformCost:
		triggered, triggeredValue, thresholdValue, details = s.evalPlatformCost(condition)
	case model.AlertTypeErrorRate:
		triggered, triggeredValue, thresholdValue, details = s.evalErrorRate(condition)
	case model.AlertTypeHighLatency:
		triggered, triggeredValue, thresholdValue, details = s.evalHighLatency(condition)
	default:
		return
	}

	if !triggered {
		return
	}

	s.triggerAlert(rule, triggeredValue, thresholdValue, details)
}

// --- Budget Threshold / Exceeded ---
func (s *AlertService) evalBudget(rule model.AlertRule, cond map[string]interface{}) (bool, float64, float64, map[string]interface{}) {
	threshold := getFloat(cond, "threshold", 0.8)
	yearMonth := time.Now().Format("2006-01")

	// 如果指定了租户，只检查该租户
	tenantIDs := []int64{}
	if rule.TenantID > 0 {
		tenantIDs = append(tenantIDs, rule.TenantID)
	} else {
		// 全局规则：检查所有有预算的租户
		tenants, _, err := s.tenantRepo.List(1, 1000)
		if err != nil {
			return false, 0, 0, nil
		}
		for _, t := range tenants {
			tenantIDs = append(tenantIDs, t.ID)
		}
	}

	for _, tid := range tenantIDs {
		budget, err := s.budgetRepo.GetByTenantID(tid)
		if err != nil || budget.MonthlyLimit <= 0 {
			continue
		}

		cost, err := s.billingRepo.GetMonthlyTotal(tid, yearMonth)
		if err != nil {
			continue
		}

		limit := budget.MonthlyLimit * threshold
		if cost >= limit {
			return true, cost, limit, map[string]interface{}{
				"tenant_id":     tid,
				"monthly_limit": budget.MonthlyLimit,
				"current_cost":  cost,
				"threshold":     threshold,
				"year_month":    yearMonth,
			}
		}
	}
	return false, 0, 0, nil
}

// --- Daily Spike ---
func (s *AlertService) evalDailySpike(rule model.AlertRule, cond map[string]interface{}) (bool, float64, float64, map[string]interface{}) {
	multiplier := getFloat(cond, "multiplier", 3)
	minAmount := getFloat(cond, "min_amount", 10)
	today := time.Now().Format("2006-01-02")

	// 查询今日平台总成本
	todayCost, err := s.logRepo.GetDailyCost(today)
	if err != nil || todayCost < minAmount {
		return false, 0, 0, nil
	}

	// 查询过去7天平均
	avg7d, err := s.logRepo.GetAvgDailyCost(7)
	if err != nil || avg7d <= 0 {
		return false, 0, 0, nil
	}

	threshold := avg7d * multiplier
	if todayCost > threshold {
		return true, todayCost, threshold, map[string]interface{}{
			"today_cost":     todayCost,
			"avg_7d_cost":    avg7d,
			"multiplier":     multiplier,
			"date":           today,
		}
	}
	return false, 0, 0, nil
}

// --- Platform Cost ---
func (s *AlertService) evalPlatformCost(cond map[string]interface{}) (bool, float64, float64, map[string]interface{}) {
	dailyBudget := getFloat(cond, "daily_budget", 5000)
	today := time.Now().Format("2006-01-02")

	todayCost, err := s.logRepo.GetDailyCost(today)
	if err != nil {
		return false, 0, 0, nil
	}

	if todayCost > dailyBudget {
		return true, todayCost, dailyBudget, map[string]interface{}{
			"daily_cost":   todayCost,
			"daily_budget": dailyBudget,
			"date":         today,
		}
	}
	return false, 0, 0, nil
}

// --- Error Rate ---
func (s *AlertService) evalErrorRate(cond map[string]interface{}) (bool, float64, float64, map[string]interface{}) {
	threshold := getFloat(cond, "threshold", 0.1)
	windowMin := getFloat(cond, "window_minutes", 10)
	minReqs := getFloat(cond, "min_requests", 50)

	since := time.Now().Add(-time.Duration(windowMin) * time.Minute)
	total, errors, err := s.logRepo.GetErrorStats(since)
	if err != nil || float64(total) < minReqs {
		return false, 0, 0, nil
	}

	rate := float64(errors) / float64(total)
	if rate > threshold {
		return true, rate, threshold, map[string]interface{}{
			"total_requests": total,
			"error_count":    errors,
			"error_rate":     rate,
			"window_minutes": windowMin,
		}
	}
	return false, 0, 0, nil
}

// --- High Latency ---
func (s *AlertService) evalHighLatency(cond map[string]interface{}) (bool, float64, float64, map[string]interface{}) {
	p95ThresholdMs := getFloat(cond, "p95_threshold_ms", 30000)
	windowMin := getFloat(cond, "window_minutes", 10)

	since := time.Now().Add(-time.Duration(windowMin) * time.Minute)
	p95, err := s.logRepo.GetP95Latency(since)
	if err != nil || p95 <= 0 {
		return false, 0, 0, nil
	}

	p95Ms := p95 * 1000 // seconds -> ms
	if p95Ms > p95ThresholdMs {
		return true, p95Ms, p95ThresholdMs, map[string]interface{}{
			"p95_latency_ms": p95Ms,
			"threshold_ms":   p95ThresholdMs,
			"window_minutes": windowMin,
		}
	}
	return false, 0, 0, nil
}

// --- Trigger & Notify ---
func (s *AlertService) triggerAlert(rule model.AlertRule, triggeredValue, thresholdValue float64, details map[string]interface{}) {
	detailsJSON, _ := json.Marshal(details)

	history := &model.AlertHistory{
		RuleID:         rule.ID,
		RuleName:       rule.Name,
		Type:           rule.Type,
		Severity:       rule.Severity,
		TenantID:       rule.TenantID,
		Details:        string(detailsJSON),
		TriggeredValue: triggeredValue,
		ThresholdValue: thresholdValue,
	}

	if err := s.historyRepo.Create(history); err != nil {
		s.logger.Error("save alert history failed", zap.Error(err))
		return
	}

	s.setSilence(rule.ID)

	s.logger.Warn("alert triggered",
		zap.String("rule", rule.Name),
		zap.String("severity", rule.Severity),
		zap.String("type", rule.Type),
		zap.Float64("triggered_value", triggeredValue),
		zap.Float64("threshold_value", thresholdValue))

	// 异步发送通知
	go s.sendNotifications(rule, history, details)
}

func (s *AlertService) sendNotifications(rule model.AlertRule, history *model.AlertHistory, details map[string]interface{}) {
	var channels map[string]interface{}
	json.Unmarshal([]byte(rule.Channels), &channels)

	webhookURL, _ := channels["webhook_url"].(string)
	if webhookURL != "" {
		s.sendWebhook(webhookURL, rule, history, details)
	}

	// 标记已通知
	s.historyRepo.Create(&model.AlertHistory{}) // already created above; just mark
	// Update notified flag
	s.markNotified(history.ID)
}

func (s *AlertService) markNotified(historyID int64) {
	// Directly update via repo's db (simple approach)
	s.historyRepo.Resolve(historyID) // reusing resolve for notified flag
}

func (s *AlertService) sendWebhook(url string, rule model.AlertRule, history *model.AlertHistory, details map[string]interface{}) {
	payload := map[string]interface{}{
		"alert_name":      rule.Name,
		"type":            rule.Type,
		"severity":        rule.Severity,
		"triggered_value": history.TriggeredValue,
		"threshold_value": history.ThresholdValue,
		"details":         details,
		"triggered_at":    history.CreatedAt.Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		s.logger.Error("marshal webhook payload failed", zap.Error(err))
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		s.logger.Error("send webhook failed", zap.String("url", url), zap.Error(err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		s.logger.Warn("webhook returned non-2xx", zap.String("url", url), zap.Int("status", resp.StatusCode))
	}
}

// --- Silence Management ---
func (s *AlertService) isSilenced(ruleID int64, silenceSec int) bool {
	s.silenceMu.RLock()
	defer s.silenceMu.RUnlock()

	if lastTriggered, ok := s.silenceCache[ruleID]; ok {
		return time.Since(lastTriggered) < time.Duration(silenceSec)*time.Second
	}
	return false
}

func (s *AlertService) setSilence(ruleID int64) {
	s.silenceMu.Lock()
	defer s.silenceMu.Unlock()
	s.silenceCache[ruleID] = time.Now()
}

// CheckPerRequestCost 实时检查单次请求成本 (供 ChatService 在请求完成后调用)
func (s *AlertService) CheckPerRequestCost(cost float64, modelID, providerID string, tenantID int64) {
	rules, err := s.ruleRepo.ListByType(model.AlertTypePerRequestCost)
	if err != nil {
		return
	}

	for _, rule := range rules {
		if s.isSilenced(rule.ID, rule.SilenceSeconds) {
			continue
		}
		if rule.TenantID > 0 && rule.TenantID != tenantID {
			continue
		}

		var cond map[string]interface{}
		json.Unmarshal([]byte(rule.Condition), &cond)
		maxCost := getFloat(cond, "max_cost", 10)

		if cost > maxCost {
			s.triggerAlert(rule, cost, maxCost, map[string]interface{}{
				"model_id":    modelID,
				"provider_id": providerID,
				"tenant_id":   tenantID,
				"request_cost": cost,
			})
		}
	}
}

// --- Helpers ---
func getFloat(m map[string]interface{}, key string, defaultVal float64) float64 {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case float64:
			return val
		case int:
			return float64(val)
		case json.Number:
			f, _ := val.Float64()
			return f
		}
	}
	return defaultVal
}
