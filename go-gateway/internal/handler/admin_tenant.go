package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

type AdminTenantHandler struct {
	tenantRepo *repo.TenantRepo
	budgetRepo *repo.BudgetRepo
}

func NewAdminTenantHandler(tenantRepo *repo.TenantRepo, budgetRepo *repo.BudgetRepo) *AdminTenantHandler {
	return &AdminTenantHandler{tenantRepo: tenantRepo, budgetRepo: budgetRepo}
}

// CreateTenant POST /admin/v1/tenants
func (h *AdminTenantHandler) CreateTenant(c *gin.Context) {
	var req struct {
		Name          string  `json:"name" binding:"required"`
		Email         string  `json:"email"`
		Tier          string  `json:"tier"`
		MonthlyBudget float64 `json:"monthly_budget"`
		DailyBudget   float64 `json:"daily_budget"`
		PerReqMax     float64 `json:"per_req_max"`
		RateLimitRPM  int     `json:"rate_limit_rpm"`
		RouteStrategy string  `json:"route_strategy"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	tenant := &model.Tenant{
		Name:          req.Name,
		Email:         req.Email,
		Status:        1,
		Tier:          defaultStr(req.Tier, "free"),
		MonthlyBudget: req.MonthlyBudget,
		DailyBudget:   req.DailyBudget,
		PerReqMax:     defaultFloat(req.PerReqMax, 1.0),
		RateLimitRPM:  defaultInt(req.RateLimitRPM, 60),
		RouteStrategy: defaultStr(req.RouteStrategy, "balanced"),
	}

	if err := h.tenantRepo.Create(tenant); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusCreated, tenant)
}

// GetTenant GET /admin/v1/tenants/:id
func (h *AdminTenantHandler) GetTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant id", "type": "invalid_request_error"}})
		return
	}
	tenant, err := h.tenantRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"message": "tenant not found", "type": "not_found"}})
		return
	}
	c.JSON(http.StatusOK, tenant)
}

// ListTenants GET /admin/v1/tenants
func (h *AdminTenantHandler) ListTenants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	tenants, total, err := h.tenantRepo.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tenants, "total": total, "page": page, "page_size": pageSize})
}

// UpdateBudget PUT /admin/v1/tenants/:id/budget
func (h *AdminTenantHandler) UpdateBudget(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant id", "type": "invalid_request_error"}})
		return
	}

	var req struct {
		MonthlyLimit   float64 `json:"monthly_limit"`
		DailyLimit     float64 `json:"daily_limit"`
		PerRequestMax  float64 `json:"per_request_max"`
		AlertThreshold float64 `json:"alert_threshold"`
		ActionOnLimit  string  `json:"action_on_limit"`
		DegradeModel   string  `json:"degrade_model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	budget := &model.TenantBudget{
		TenantID:       id,
		MonthlyLimit:   req.MonthlyLimit,
		DailyLimit:     req.DailyLimit,
		PerRequestMax:  req.PerRequestMax,
		AlertThreshold: defaultFloat(req.AlertThreshold, 0.8),
		ActionOnLimit:  defaultStr(req.ActionOnLimit, "reject"),
		DegradeModel:   req.DegradeModel,
	}

	if err := h.budgetRepo.Upsert(budget); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, budget)
}

func defaultStr(val, def string) string {
	if val == "" {
		return def
	}
	return val
}

func defaultFloat(val, def float64) float64 {
	if val == 0 {
		return def
	}
	return val
}

func defaultInt(val, def int) int {
	if val == 0 {
		return def
	}
	return val
}
