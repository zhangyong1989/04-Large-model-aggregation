package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/pkg/crypto"
	"llm-gateway/internal/repo"
)

type AdminApiKeyHandler struct {
	apiKeyRepo *repo.ApiKeyRepo
	tenantRepo *repo.TenantRepo
}

func NewAdminApiKeyHandler(apiKeyRepo *repo.ApiKeyRepo, tenantRepo *repo.TenantRepo) *AdminApiKeyHandler {
	return &AdminApiKeyHandler{apiKeyRepo: apiKeyRepo, tenantRepo: tenantRepo}
}

// CreateKey POST /admin/v1/tenants/:id/keys
func (h *AdminApiKeyHandler) CreateKey(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant id", "type": "invalid_request_error"}})
		return
	}

	// 确认租户存在
	if _, err := h.tenantRepo.FindByID(tenantID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"message": "tenant not found", "type": "not_found"}})
		return
	}

	var req struct {
		Name         string `json:"name"`
		RateLimitRPM int    `json:"rate_limit_rpm"`
	}
	_ = c.ShouldBindJSON(&req)

	raw, prefix, hash, err := crypto.GenerateAPIKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	key := &model.ApiKey{
		TenantID:     tenantID,
		KeyHash:      hash,
		KeyPrefix:    prefix,
		Name:         req.Name,
		RateLimitRPM: defaultInt(req.RateLimitRPM, 60),
		Status:       1,
	}

	if err := h.apiKeyRepo.Create(key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	// 返回一次性的完整 key（之后不可再查看）
	c.JSON(http.StatusCreated, gin.H{
		"id":         key.ID,
		"tenant_id":  key.TenantID,
		"key":        raw,
		"key_prefix": key.KeyPrefix,
		"name":       key.Name,
		"message":    "Save this key securely. It will not be shown again.",
	})
}

// RevokeKey DELETE /admin/v1/tenants/:id/keys/:keyId
func (h *AdminApiKeyHandler) RevokeKey(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant id", "type": "invalid_request_error"}})
		return
	}
	keyID, err := strconv.ParseInt(c.Param("keyId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid key id", "type": "invalid_request_error"}})
		return
	}

	if err := h.apiKeyRepo.Revoke(keyID, tenantID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "key revoked"})
}

// ListKeys GET /admin/v1/tenants/:id/keys
func (h *AdminApiKeyHandler) ListKeys(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "invalid tenant id", "type": "invalid_request_error"}})
		return
	}

	keys, err := h.apiKeyRepo.ListByTenant(tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": keys})
}
