package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// AdminAlertHandler 告警规则管理 API
type AdminAlertHandler struct {
	ruleRepo    *repo.AlertRuleRepo
	historyRepo *repo.AlertHistoryRepo
}

func NewAdminAlertHandler(ruleRepo *repo.AlertRuleRepo, historyRepo *repo.AlertHistoryRepo) *AdminAlertHandler {
	return &AdminAlertHandler{ruleRepo: ruleRepo, historyRepo: historyRepo}
}

// ListRules GET /admin/v1/alerts
func (h *AdminAlertHandler) ListRules(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	rules, total, err := h.ruleRepo.List(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rules, "total": total, "page": page, "page_size": pageSize})
}

// CreateRule POST /admin/v1/alerts
func (h *AdminAlertHandler) CreateRule(c *gin.Context) {
	var rule model.AlertRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if rule.Name == "" || rule.Type == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and type are required"})
		return
	}

	if err := h.ruleRepo.Create(&rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": rule})
}

// UpdateRule PUT /admin/v1/alerts/:id
func (h *AdminAlertHandler) UpdateRule(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	existing, err := h.ruleRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}

	var input model.AlertRule
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Type != "" {
		existing.Type = input.Type
	}
	if input.Severity != "" {
		existing.Severity = input.Severity
	}
	if input.Condition != "" {
		existing.Condition = input.Condition
	}
	if input.Actions != "" {
		existing.Actions = input.Actions
	}
	if input.Channels != "" {
		existing.Channels = input.Channels
	}
	if input.SilenceSeconds > 0 {
		existing.SilenceSeconds = input.SilenceSeconds
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	existing.Enabled = input.Enabled
	existing.TenantID = input.TenantID

	if err := h.ruleRepo.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

// DeleteRule DELETE /admin/v1/alerts/:id
func (h *AdminAlertHandler) DeleteRule(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.ruleRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ToggleRule PUT /admin/v1/alerts/:id/toggle
func (h *AdminAlertHandler) ToggleRule(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	rule, err := h.ruleRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}

	rule.Enabled = !rule.Enabled
	if err := h.ruleRepo.Update(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

// ListHistory GET /admin/v1/alerts/history
func (h *AdminAlertHandler) ListHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	severity := c.Query("severity")
	ruleType := c.Query("type")
	tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	records, total, err := h.historyRepo.List(page, pageSize, severity, ruleType, tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records, "total": total, "page": page, "page_size": pageSize})
}

// ResolveAlert PUT /admin/v1/alerts/history/:id/resolve
func (h *AdminAlertHandler) ResolveAlert(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.historyRepo.Resolve(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "resolved"})
}
