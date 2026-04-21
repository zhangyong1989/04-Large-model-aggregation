package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/repo"
)

type ModelsHandler struct {
	modelRepo *repo.ModelRepo
}

func NewModelsHandler(modelRepo *repo.ModelRepo) *ModelsHandler {
	return &ModelsHandler{modelRepo: modelRepo}
}

func (h *ModelsHandler) ListModels(c *gin.Context) {
	models, err := h.modelRepo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list models"})
		return
	}

	data := make([]gin.H, 0, len(models))
	for _, m := range models {
		data = append(data, gin.H{
			"id":       m.ID,
			"object":   "model",
			"owned_by": m.ProviderID,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"object": "list",
		"data":   data,
	})
}
