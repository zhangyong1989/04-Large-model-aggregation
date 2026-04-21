package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
)

// mockBudgetChecker 模拟预算检查器
type mockBudgetChecker struct {
	result *BudgetCheckResult
	err    error
}

func (m *mockBudgetChecker) PreCheck(_ context.Context, _ int64, _ float64) (*BudgetCheckResult, error) {
	return m.result, m.err
}

// mockCostEstimator 模拟成本预估器
type mockCostEstimator struct {
	cost float64
}

func (m *mockCostEstimator) EstimateCost(_ string, _ int, _ int) float64 {
	return m.cost
}

func TestBudgetCheck_Allowed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	checker := &mockBudgetChecker{
		result: &BudgetCheckResult{Allowed: true},
	}
	estimator := &mockCostEstimator{cost: 0.01}

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	tenant := &model.Tenant{ID: 1, Name: "test"}
	c.Set(ContextKeyTenant, tenant)
	c.Set(ContextKeyApiKey, &model.ApiKey{ID: 1})

	called := false
	r.Use(BudgetCheck(checker, estimator))
	r.POST("/test", func(c *gin.Context) {
		called = true
		c.Status(http.StatusOK)
	})

	c.Request = httptest.NewRequest("POST", "/test", nil)
	r.ServeHTTP(w, c.Request)

	if !called {
		t.Error("handler should have been called")
	}
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestBudgetCheck_Rejected(t *testing.T) {
	gin.SetMode(gin.TestMode)

	checker := &mockBudgetChecker{
		result: &BudgetCheckResult{
			Allowed: false,
			Action:  model.BudgetActionReject,
			Reason:  "monthly budget exceeded",
		},
	}
	estimator := &mockCostEstimator{cost: 0.01}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	r.Use(func(c *gin.Context) {
		c.Set(ContextKeyTenant, &model.Tenant{ID: 1, Name: "test"})
		c.Set(ContextKeyApiKey, &model.ApiKey{ID: 1})
		c.Next()
	})
	r.Use(BudgetCheck(checker, estimator))
	r.POST("/test", func(c *gin.Context) {
		t.Error("handler should NOT have been called")
	})

	req := httptest.NewRequest("POST", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Errorf("expected 402, got %d", w.Code)
	}
}

func TestBudgetCheck_Degrade(t *testing.T) {
	gin.SetMode(gin.TestMode)

	checker := &mockBudgetChecker{
		result: &BudgetCheckResult{
			Allowed:      false,
			Action:       model.BudgetActionDegrade,
			DegradeModel: "gpt-4o-mini",
		},
	}
	estimator := &mockCostEstimator{cost: 0.01}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	var gotDegradeModel string
	r.Use(func(c *gin.Context) {
		c.Set(ContextKeyTenant, &model.Tenant{ID: 1, Name: "test"})
		c.Set(ContextKeyApiKey, &model.ApiKey{ID: 1})
		c.Next()
	})
	r.Use(BudgetCheck(checker, estimator))
	r.POST("/test", func(c *gin.Context) {
		gotDegradeModel = GetDegradeModel(c)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest("POST", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 (degrade, not reject), got %d", w.Code)
	}
	if gotDegradeModel != "gpt-4o-mini" {
		t.Errorf("expected degrade model gpt-4o-mini, got %q", gotDegradeModel)
	}
}

func TestBudgetCheck_NoTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)

	checker := &mockBudgetChecker{
		result: &BudgetCheckResult{Allowed: false, Action: model.BudgetActionReject},
	}
	estimator := &mockCostEstimator{cost: 0.01}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)

	called := false
	r.Use(BudgetCheck(checker, estimator))
	r.POST("/test", func(c *gin.Context) {
		called = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest("POST", "/test", nil)
	r.ServeHTTP(w, req)

	if !called {
		t.Error("handler should have been called (no tenant = skip budget check)")
	}
}
