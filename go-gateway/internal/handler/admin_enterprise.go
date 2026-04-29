package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/service"
)

// AdminContentFilterHandler 内容过滤规则管理
type AdminContentFilterHandler struct {
	filterRepo *repo.ContentFilterRepo
	filterSvc  *service.ContentFilterService
}

func NewAdminContentFilterHandler(filterRepo *repo.ContentFilterRepo, filterSvc *service.ContentFilterService) *AdminContentFilterHandler {
	return &AdminContentFilterHandler{filterRepo: filterRepo, filterSvc: filterSvc}
}

func (h *AdminContentFilterHandler) ListRules(c *gin.Context) {
	list, err := h.filterRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *AdminContentFilterHandler) CreateRule(c *gin.Context) {
	var rule model.ContentFilterRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.filterRepo.Create(&rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.filterSvc.RefreshRules()
	c.JSON(http.StatusCreated, gin.H{"data": rule})
}

func (h *AdminContentFilterHandler) UpdateRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var rule model.ContentFilterRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule.ID = id
	if err := h.filterRepo.Update(&rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.filterSvc.RefreshRules()
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func (h *AdminContentFilterHandler) DeleteRule(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.filterRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.filterSvc.RefreshRules()
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// AdminWebhookHandler Webhook 配置管理
type AdminWebhookHandler struct {
	webhookRepo *repo.WebhookConfigRepo
}

func NewAdminWebhookHandler(webhookRepo *repo.WebhookConfigRepo) *AdminWebhookHandler {
	return &AdminWebhookHandler{webhookRepo: webhookRepo}
}

func (h *AdminWebhookHandler) ListWebhooks(c *gin.Context) {
	list, err := h.webhookRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (h *AdminWebhookHandler) CreateWebhook(c *gin.Context) {
	var cfg model.WebhookConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.webhookRepo.Create(&cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": cfg})
}

func (h *AdminWebhookHandler) UpdateWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var cfg model.WebhookConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg.ID = id
	if err := h.webhookRepo.Update(&cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cfg})
}

func (h *AdminWebhookHandler) DeleteWebhook(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.webhookRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// AdminAuditHandler 审计日志
type AdminAuditHandler struct {
	auditRepo *repo.AuditLogRepo
}

func NewAdminAuditHandler(auditRepo *repo.AuditLogRepo) *AdminAuditHandler {
	return &AdminAuditHandler{auditRepo: auditRepo}
}

func (h *AdminAuditHandler) ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	action := c.Query("action")
	resourceType := c.Query("resource_type")
	source := c.Query("source")
	severity := c.Query("severity")

	list, total, err := h.auditRepo.List(page, pageSize, action, resourceType, source, severity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": total})
}

// AdminCacheHandler 缓存管理
type AdminCacheHandler struct {
	cacheSvc *service.SemanticCacheService
}

func NewAdminCacheHandler(cacheSvc *service.SemanticCacheService) *AdminCacheHandler {
	return &AdminCacheHandler{cacheSvc: cacheSvc}
}

func (h *AdminCacheHandler) CacheStats(c *gin.Context) {
	total, hits := h.cacheSvc.Stats()
	c.JSON(http.StatusOK, gin.H{
		"total_entries": total,
		"total_hits":    hits,
	})
}

func (h *AdminCacheHandler) PurgeCache(c *gin.Context) {
	if err := h.cacheSvc.Purge(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cache purged"})
}
