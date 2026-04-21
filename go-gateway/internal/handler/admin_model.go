package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

type AdminModelHandler struct {
	modelRepo *repo.ModelRepo
}

func NewAdminModelHandler(modelRepo *repo.ModelRepo) *AdminModelHandler {
	return &AdminModelHandler{modelRepo: modelRepo}
}

// ListModelsAdmin GET /admin/v1/models
func (h *AdminModelHandler) ListModelsAdmin(c *gin.Context) {
	models, err := h.modelRepo.ListAllWithStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": models})
}

// CreateModel POST /admin/v1/models
func (h *AdminModelHandler) CreateModel(c *gin.Context) {
	var req struct {
		ID            string  `json:"id" binding:"required"`
		ProviderID    string  `json:"provider_id" binding:"required"`
		DisplayName   string  `json:"display_name"`
		Category      string  `json:"category"`
		ContextWindow int     `json:"context_window" binding:"required"`
		MaxOutput     int     `json:"max_output" binding:"required"`
		InputPrice    float64 `json:"input_price" binding:"required"`
		OutputPrice   float64 `json:"output_price" binding:"required"`
		Capabilities  string  `json:"capabilities"`
		RPMLimit      int     `json:"rpm_limit"`
		TPMLimit      int     `json:"tpm_limit"`
		QualityScore  float64 `json:"quality_score"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	m := &model.Model{
		ID:            req.ID,
		ProviderID:    req.ProviderID,
		DisplayName:   defaultStr(req.DisplayName, req.ID),
		Category:      defaultStr(req.Category, "chat"),
		ContextWindow: req.ContextWindow,
		MaxOutput:     req.MaxOutput,
		InputPrice:    req.InputPrice,
		OutputPrice:   req.OutputPrice,
		Capabilities:  defaultStr(req.Capabilities, "{}"),
		RPMLimit:      defaultInt(req.RPMLimit, 500),
		TPMLimit:      defaultInt(req.TPMLimit, 500000),
		QualityScore:  defaultFloat(req.QualityScore, 0.8),
		Status:        1,
	}

	if err := h.modelRepo.Create(m); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusCreated, m)
}

// UpdateModel PUT /admin/v1/models/:id
func (h *AdminModelHandler) UpdateModel(c *gin.Context) {
	id := c.Param("id")

	existing, err := h.modelRepo.FindByModelID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"message": "model not found", "type": "not_found"}})
		return
	}

	var req struct {
		DisplayName   *string  `json:"display_name"`
		InputPrice    *float64 `json:"input_price"`
		OutputPrice   *float64 `json:"output_price"`
		Capabilities  *string  `json:"capabilities"`
		RPMLimit      *int     `json:"rpm_limit"`
		TPMLimit      *int     `json:"tpm_limit"`
		QualityScore  *float64 `json:"quality_score"`
		Status        *int16   `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	if req.DisplayName != nil {
		existing.DisplayName = *req.DisplayName
	}
	if req.InputPrice != nil {
		existing.InputPrice = *req.InputPrice
	}
	if req.OutputPrice != nil {
		existing.OutputPrice = *req.OutputPrice
	}
	if req.Capabilities != nil {
		existing.Capabilities = *req.Capabilities
	}
	if req.RPMLimit != nil {
		existing.RPMLimit = *req.RPMLimit
	}
	if req.TPMLimit != nil {
		existing.TPMLimit = *req.TPMLimit
	}
	if req.QualityScore != nil {
		existing.QualityScore = *req.QualityScore
	}
	if req.Status != nil {
		existing.Status = *req.Status
	}

	if err := h.modelRepo.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}
	c.JSON(http.StatusOK, existing)
}
