package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/repo"
)

type AdminBillingHandler struct {
	billingRepo      *repo.BillingRepo
	logRepo          *repo.LogRepo
	providerRepo     *repo.ProviderRepo
	alertHistoryRepo *repo.AlertHistoryRepo
}

func NewAdminBillingHandler(billingRepo *repo.BillingRepo, logRepo *repo.LogRepo, providerRepo *repo.ProviderRepo, alertHistoryRepo *repo.AlertHistoryRepo) *AdminBillingHandler {
	return &AdminBillingHandler{billingRepo: billingRepo, logRepo: logRepo, providerRepo: providerRepo, alertHistoryRepo: alertHistoryRepo}
}

// BillingSummary GET /admin/v1/billing/summary
func (h *AdminBillingHandler) BillingSummary(c *gin.Context) {
	yearMonth := c.DefaultQuery("year_month", time.Now().Format("2006-01"))
	tenantIDStr := c.Query("tenant_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	if tenantIDStr != "" {
		tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant_id", "type": "invalid_request_error"}})
			return
		}
		records, err := h.billingRepo.GetMonthly(tenantID, yearMonth)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": records, "year_month": yearMonth, "tenant_id": tenantID})
		return
	}

	records, total, err := h.billingRepo.ListAll(yearMonth, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "page_size": pageSize, "year_month": yearMonth})
}

// BillingUsage GET /admin/v1/billing/usage
func (h *AdminBillingHandler) BillingUsage(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	var tenantID int64
	if v := c.Query("tenant_id"); v != "" {
		tenantID, _ = strconv.ParseInt(v, 10, 64)
	}
	modelID := c.Query("model")

	var start, end time.Time
	if v := c.Query("start"); v != "" {
		start, _ = time.Parse("2006-01-02", v)
	}
	if v := c.Query("end"); v != "" {
		end, _ = time.Parse("2006-01-02", v)
		end = end.Add(24*time.Hour - time.Second) // end of day
	}

	records, total, err := h.logRepo.ListUsage(tenantID, modelID, start, end, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "page_size": pageSize})
}

// DashboardMetrics GET /admin/v1/dashboard/metrics
func (h *AdminBillingHandler) DashboardMetrics(c *gin.Context) {
	yearMonth := c.DefaultQuery("year_month", time.Now().Format("2006-01"))

	summary, err := h.billingRepo.GetDashboardSummary(yearMonth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	topModels, err := h.billingRepo.GetTopModels(yearMonth, 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"year_month": yearMonth,
		"summary":    summary,
		"top_models": topModels,
	})
}

// DashboardRealtime GET /admin/v1/dashboard/realtime
func (h *AdminBillingHandler) DashboardRealtime(c *gin.Context) {
	yearMonth := time.Now().Format("2006-01")

	current, err := h.billingRepo.GetDashboardSummary(yearMonth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	previous, err := h.billingRepo.GetPreviousMonthSummary(yearMonth)
	if err != nil {
		previous = &repo.DashboardSummary{}
	}

	// Calculate trends (percentage change)
	calcTrend := func(cur, prev int64) float64 {
		if prev == 0 {
			if cur > 0 {
				return 100
			}
			return 0
		}
		return float64(cur-prev) / float64(prev) * 100
	}
	calcTrendF := func(cur, prev float64) float64 {
		if prev == 0 {
			if cur > 0 {
				return 100
			}
			return 0
		}
		return (cur - prev) / prev * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"summary": current,
		"trends": gin.H{
			"requests": calcTrend(current.TotalRequests, previous.TotalRequests),
			"tokens":   calcTrend(current.TotalInputTokens+current.TotalOutputTokens, previous.TotalInputTokens+previous.TotalOutputTokens),
			"cost":     calcTrendF(current.TotalCost, previous.TotalCost),
			"revenue":  calcTrendF(current.TotalRevenue, previous.TotalRevenue),
			"profit":   calcTrendF(current.TotalProfit, previous.TotalProfit),
		},
	})
}

// DashboardTrend GET /admin/v1/dashboard/trend
func (h *AdminBillingHandler) DashboardTrend(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days < 1 || days > 90 {
		days = 7
	}

	trend, err := h.billingRepo.GetDailyTrend(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": trend, "days": days})
}

// ProvidersHealth GET /admin/v1/providers/health
func (h *AdminBillingHandler) ProvidersHealth(c *gin.Context) {
	providers, err := h.providerRepo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	type ProviderHealth struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Status       int16  `json:"status"`
		HealthStatus string `json:"health_status"`
		BaseURL      string `json:"base_url"`
	}

	var result []ProviderHealth
	for _, p := range providers {
		result = append(result, ProviderHealth{
			ID:           p.ID,
			Name:         p.Name,
			Status:       p.Status,
			HealthStatus: p.HealthStatus,
			BaseURL:      p.BaseURL,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// RecentAlerts GET /admin/v1/dashboard/alerts
func (h *AdminBillingHandler) RecentAlerts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if limit < 1 || limit > 20 {
		limit = 5
	}

	alerts, _, err := h.alertHistoryRepo.List(1, limit, "", "", 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": alerts})
}
