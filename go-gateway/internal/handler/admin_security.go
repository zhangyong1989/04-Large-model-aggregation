package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/middleware"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/service"
)

// ---- IP Rule Handler ----

type AdminIPRuleHandler struct {
	ipRepo   *repo.IPRuleRepo
	ipAccess *middleware.IPAccessMiddleware
}

func NewAdminIPRuleHandler(ipRepo *repo.IPRuleRepo, ipAccess *middleware.IPAccessMiddleware) *AdminIPRuleHandler {
	return &AdminIPRuleHandler{ipRepo: ipRepo, ipAccess: ipAccess}
}

func (h *AdminIPRuleHandler) ListRules(c *gin.Context) {
	var tenantID *int64
	if tid := c.Query("tenant_id"); tid != "" {
		id, _ := strconv.ParseInt(tid, 10, 64)
		tenantID = &id
	}
	list, err := h.ipRepo.List(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *AdminIPRuleHandler) CreateRule(c *gin.Context) {
	var req struct {
		TenantID    *int64 `json:"tenant_id"`
		IPPattern   string `json:"ip_pattern" binding:"required"`
		RuleType    string `json:"rule_type"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ruleType := req.RuleType
	if ruleType == "" {
		ruleType = "deny"
	}
	rule := &model.IPRule{
		TenantID:    req.TenantID,
		IPPattern:   req.IPPattern,
		RuleType:    ruleType,
		Description: req.Description,
		Enabled:     true,
	}
	if err := h.ipRepo.Create(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.ipAccess.Refresh()
	c.JSON(http.StatusCreated, gin.H{"data": rule})
}

func (h *AdminIPRuleHandler) UpdateRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rule, err := h.ipRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}
	var req struct {
		IPPattern   *string `json:"ip_pattern"`
		RuleType    *string `json:"rule_type"`
		Description *string `json:"description"`
		Enabled     *bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.IPPattern != nil {
		rule.IPPattern = *req.IPPattern
	}
	if req.RuleType != nil {
		rule.RuleType = *req.RuleType
	}
	if req.Description != nil {
		rule.Description = *req.Description
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}
	if err := h.ipRepo.Update(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.ipAccess.Refresh()
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func (h *AdminIPRuleHandler) DeleteRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.ipRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.ipAccess.Refresh()
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// BatchImport 批量导入 IP 规则
func (h *AdminIPRuleHandler) BatchImport(c *gin.Context) {
	var req struct {
		TenantID  *int64   `json:"tenant_id"`
		RuleType  string   `json:"rule_type"`
		IPs       []string `json:"ips" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ruleType := req.RuleType
	if ruleType == "" {
		ruleType = "deny"
	}
	created := 0
	for _, ip := range req.IPs {
		if ip == "" {
			continue
		}
		rule := &model.IPRule{
			TenantID:  req.TenantID,
			IPPattern: ip,
			RuleType:  ruleType,
			Enabled:   true,
		}
		if err := h.ipRepo.Create(rule); err == nil {
			created++
		}
	}
	go h.ipAccess.Refresh()
	c.JSON(http.StatusOK, gin.H{"imported": created, "total": len(req.IPs)})
}

// ---- Prompt Guard Handler ----

type AdminPromptGuardHandler struct {
	ruleRepo *repo.PromptGuardRuleRepo
	logRepo  *repo.PromptGuardLogRepo
	guardSvc *service.PromptGuardService
}

func NewAdminPromptGuardHandler(ruleRepo *repo.PromptGuardRuleRepo, logRepo *repo.PromptGuardLogRepo, guardSvc *service.PromptGuardService) *AdminPromptGuardHandler {
	return &AdminPromptGuardHandler{
		ruleRepo: ruleRepo,
		logRepo:  logRepo,
		guardSvc: guardSvc,
	}
}

func (h *AdminPromptGuardHandler) ListRules(c *gin.Context) {
	list, err := h.ruleRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *AdminPromptGuardHandler) CreateRule(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Category string `json:"category" binding:"required"`
		Pattern  string `json:"pattern" binding:"required"`
		Score    int    `json:"score"`
		Action   string `json:"action"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Score <= 0 {
		req.Score = 50
	}
	if req.Action == "" {
		req.Action = "warn"
	}
	rule := &model.PromptGuardRule{
		Name:     req.Name,
		Category: req.Category,
		Pattern:  req.Pattern,
		Score:    req.Score,
		Action:   req.Action,
		Enabled:  true,
	}
	if err := h.ruleRepo.Create(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.guardSvc.RefreshRules()
	c.JSON(http.StatusCreated, gin.H{"data": rule})
}

func (h *AdminPromptGuardHandler) UpdateRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rule, err := h.ruleRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}
	var req struct {
		Name     *string `json:"name"`
		Category *string `json:"category"`
		Pattern  *string `json:"pattern"`
		Score    *int    `json:"score"`
		Action   *string `json:"action"`
		Enabled  *bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Name != nil {
		rule.Name = *req.Name
	}
	if req.Category != nil {
		rule.Category = *req.Category
	}
	if req.Pattern != nil {
		rule.Pattern = *req.Pattern
	}
	if req.Score != nil {
		rule.Score = *req.Score
	}
	if req.Action != nil {
		rule.Action = *req.Action
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}
	if err := h.ruleRepo.Update(rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.guardSvc.RefreshRules()
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func (h *AdminPromptGuardHandler) DeleteRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	rule, err := h.ruleRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
		return
	}
	if rule.IsBuiltin {
		c.JSON(http.StatusForbidden, gin.H{"error": "cannot delete builtin rule, disable it instead"})
		return
	}
	if err := h.ruleRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	go h.guardSvc.RefreshRules()
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *AdminPromptGuardHandler) ListLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	category := c.Query("category")
	var tenantID *int64
	if tid := c.Query("tenant_id"); tid != "" {
		id, _ := strconv.ParseInt(tid, 10, 64)
		tenantID = &id
	}
	list, total, err := h.logRepo.List(page, pageSize, category, tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": total})
}

func (h *AdminPromptGuardHandler) Stats(c *gin.Context) {
	stats, err := h.logRepo.Stats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}
