package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

type AdminABHandler struct {
	expRepo    *repo.ABExperimentRepo
	resultRepo *repo.ABResultRepo
}

func NewAdminABHandler(expRepo *repo.ABExperimentRepo, resultRepo *repo.ABResultRepo) *AdminABHandler {
	return &AdminABHandler{expRepo: expRepo, resultRepo: resultRepo}
}

// ListExperiments 获取实验列表
func (h *AdminABHandler) ListExperiments(c *gin.Context) {
	status := c.Query("status")
	list, err := h.expRepo.List(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// CreateExperiment 创建实验
func (h *AdminABHandler) CreateExperiment(c *gin.Context) {
	var exp model.ABExperiment
	if err := c.ShouldBindJSON(&exp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if exp.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	if exp.Status == "" {
		exp.Status = model.ABStatusDraft
	}
	if err := h.expRepo.Create(&exp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": exp})
}

// UpdateExperiment 更新实验
func (h *AdminABHandler) UpdateExperiment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	exp, err := h.expRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	var req model.ABExperiment
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exp.Name = req.Name
	exp.Description = req.Description
	exp.Variants = req.Variants
	exp.TenantID = req.TenantID
	exp.ModelFilter = req.ModelFilter
	exp.StartAt = req.StartAt
	exp.EndAt = req.EndAt

	if err := h.expRepo.Update(exp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": exp})
}

// DeleteExperiment 删除实验
func (h *AdminABHandler) DeleteExperiment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.expRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// UpdateStatus 更新实验状态 (running / paused / completed)
func (h *AdminABHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	exp, err := h.expRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	switch req.Status {
	case model.ABStatusRunning, model.ABStatusPaused, model.ABStatusCompleted:
		exp.Status = req.Status
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status, must be running/paused/completed"})
		return
	}

	if err := h.expRepo.Update(exp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": exp})
}

// GetResults 获取实验结果
func (h *AdminABHandler) GetResults(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	results, err := h.resultRepo.ListByExperiment(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": results})
}
