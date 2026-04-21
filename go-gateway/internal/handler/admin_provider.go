package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

type AdminProviderHandler struct {
	providerRepo *repo.ProviderRepo
}

func NewAdminProviderHandler(providerRepo *repo.ProviderRepo) *AdminProviderHandler {
	return &AdminProviderHandler{providerRepo: providerRepo}
}

// ListProviders GET /admin/v1/providers
func (h *AdminProviderHandler) ListProviders(c *gin.Context) {
	providers, err := h.providerRepo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": providers})
}

// CreateProvider POST /admin/v1/providers
func (h *AdminProviderHandler) CreateProvider(c *gin.Context) {
	var req struct {
		ID           string `json:"id" binding:"required"`
		Name         string `json:"name" binding:"required"`
		BaseURL      string `json:"base_url" binding:"required"`
		AuthConfig   string `json:"auth_config" binding:"required"`
		OpenAICompat bool   `json:"openai_compat"`
		Priority     int    `json:"priority"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	p := &model.Provider{
		ID:           req.ID,
		Name:         req.Name,
		BaseURL:      req.BaseURL,
		AuthConfig:   req.AuthConfig,
		OpenAICompat: req.OpenAICompat,
		Priority:     defaultInt(req.Priority, 100),
		Status:       1,
		HealthStatus: "healthy",
	}

	if err := h.providerRepo.Create(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusCreated, p)
}

// UpdateProviderStatus PUT /admin/v1/providers/:id/status
func (h *AdminProviderHandler) UpdateProviderStatus(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Status int16 `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	if req.Status != 0 && req.Status != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": "status must be 0 (disabled) or 1 (enabled)", "type": "invalid_request_error"}})
		return
	}

	if err := h.providerRepo.UpdateStatus(id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "status updated", "id": id, "status": req.Status})
}
