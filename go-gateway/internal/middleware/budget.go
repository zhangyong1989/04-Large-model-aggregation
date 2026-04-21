package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
)

// BudgetChecker 预算检查接口 (避免循环引用 service 包)
type BudgetChecker interface {
	PreCheck(ctx context.Context, tenantID int64, estimatedCost float64) (*BudgetCheckResult, error)
}

// CostEstimator 成本预估接口 (避免循环引用 service 包)
type CostEstimator interface {
	EstimateCost(modelID string, inputTokens int, maxOutputTokens int) float64
}

// BudgetCheckResult 预算检查结果
type BudgetCheckResult struct {
	Allowed      bool
	Action       model.BudgetAction
	DegradeModel string
	Reason       string
}

// BudgetCheck 预算检查中间件
func BudgetCheck(checker BudgetChecker, estimator CostEstimator) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant := GetTenant(c)
		if tenant == nil {
			c.Next()
			return
		}

		estimatedCost := estimator.EstimateCost("gpt-4o-mini", 500, 500)

		result, err := checker.PreCheck(c.Request.Context(), tenant.ID, estimatedCost)
		if err != nil {
			c.Next()
			return
		}

		if !result.Allowed {
			switch result.Action {
			case model.BudgetActionReject:
				c.AbortWithStatusJSON(http.StatusPaymentRequired, gin.H{
					"error": map[string]any{
						"message": "Budget exceeded: " + result.Reason,
						"type":    "budget_exceeded",
						"code":    "budget_exceeded",
					},
				})
				return

			case model.BudgetActionDegrade:
				if result.DegradeModel != "" {
					c.Set("budget_degrade_model", result.DegradeModel)
				}
				c.Next()
				return
			}
		}

		c.Next()
	}
}

// GetDegradeModel 从 context 获取预算降级模型（如果有）
func GetDegradeModel(c *gin.Context) string {
	if v, ok := c.Get("budget_degrade_model"); ok {
		return v.(string)
	}
	return ""
}
