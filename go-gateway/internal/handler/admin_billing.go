package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/repo"
)

type AdminBillingHandler struct {
	billingRepo *repo.BillingRepo
	logRepo     *repo.LogRepo
}

func NewAdminBillingHandler(billingRepo *repo.BillingRepo, logRepo *repo.LogRepo) *AdminBillingHandler {
	return &AdminBillingHandler{billingRepo: billingRepo, logRepo: logRepo}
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
