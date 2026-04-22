package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"llm-gateway/internal/provider"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/router"
	"llm-gateway/internal/stream"
)

// AdminAIChatHandler handles AI assistant requests from the admin panel.
// It uses the system's own provider configuration so admins don't need to configure API keys.
type AdminAIChatHandler struct {
	engine      *router.Engine
	modelRepo   *repo.ModelRepo
	logger      *zap.Logger
	systemModel string // preferred model for AI assistant
}

func NewAdminAIChatHandler(engine *router.Engine, modelRepo *repo.ModelRepo, logger *zap.Logger) *AdminAIChatHandler {
	return &AdminAIChatHandler{
		engine:      engine,
		modelRepo:   modelRepo,
		logger:      logger,
		systemModel: "", // auto-detect
	}
}

const adminSystemPrompt = `你是 LLM Gateway 运营管理平台的 AI 助手。你可以帮助管理员完成以下任务：
1. 回答关于平台功能的问题
2. 提供操作指引
3. 分析数据和状态

请用简洁、友好的中文回答。如果用户的问题超出了你的能力范围，请诚实告知。`

// getAvailableModel finds the first available model in the system
func (h *AdminAIChatHandler) getAvailableModel() string {
	if h.systemModel != "" {
		return h.systemModel
	}
	models, err := h.modelRepo.ListAll()
	if err != nil || len(models) == 0 {
		return "gpt-4o" // fallback
	}
	// prefer gpt-4o or gpt-3.5-turbo if available
	for _, m := range models {
		if m.ID == "gpt-4o" || m.ID == "gpt-3.5-turbo" || m.ID == "gpt-4o-mini" {
			h.systemModel = m.ID
			return m.ID
		}
	}
	h.systemModel = models[0].ID
	return models[0].ID
}

// Chat POST /admin/v1/ai/chat - non-streaming AI chat
func (h *AdminAIChatHandler) Chat(c *gin.Context) {
	var req struct {
		Messages []provider.Message `json:"messages" binding:"required"`
		Stream   bool               `json:"stream"`
		Model    string             `json:"model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": err.Error(), "type": "invalid_request_error"}})
		return
	}

	modelID := req.Model
	if modelID == "" {
		modelID = h.getAvailableModel()
	}

	// Prepend system prompt
	messages := append([]provider.Message{{
		Role:    "system",
		Content: adminSystemPrompt,
	}}, req.Messages...)

	chatReq := &provider.ChatRequest{
		Model:    modelID,
		Messages: messages,
		Stream:   req.Stream,
	}

	if req.Stream {
		h.handleStream(c, chatReq)
		return
	}

	// Non-streaming
	route, llm, err := h.engine.Resolve(modelID)
	if err != nil {
		h.logger.Error("AI chat resolve failed", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{
			"message": fmt.Sprintf("没有可用的模型: %v", err),
			"type":    "service_unavailable",
		}})
		return
	}

	chatReq.Model = route.ModelID
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	result, err := llm.ChatCompletion(ctx, chatReq)
	if err != nil {
		h.logger.Error("AI chat completion failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *AdminAIChatHandler) handleStream(c *gin.Context, req *provider.ChatRequest) {
	modelID := req.Model
	route, llm, err := h.engine.Resolve(modelID)
	if err != nil {
		h.logger.Error("AI stream resolve failed", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{
			"message": fmt.Sprintf("没有可用的模型: %v", err),
			"type":    "service_unavailable",
		}})
		return
	}

	req.Model = route.ModelID
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()

	eventCh, err := llm.ChatCompletionStream(ctx, req)
	if err != nil {
		h.logger.Error("AI stream start failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	writer, err := stream.NewSSEWriter(c.Writer)
	if err != nil {
		h.logger.Error("sse writer init failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": "SSE init failed", "type": "server_error"}})
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-eventCh:
			if !ok {
				writer.WriteDone()
				return
			}
			if evt.Err != nil {
				if evt.Err != io.EOF {
					writer.WriteError(evt.Err)
				}
				writer.WriteDone()
				return
			}
			if evt.Chunk != nil {
				if err := writer.WriteChunk(evt.Chunk); err != nil {
					return
				}
			}
			if evt.Done {
				writer.WriteDone()
				return
			}
		}
	}
}

// AvailableModels GET /admin/v1/ai/models - returns models available for AI assistant
func (h *AdminAIChatHandler) AvailableModels(c *gin.Context) {
	models, err := h.modelRepo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"message": err.Error(), "type": "server_error"}})
		return
	}

	type ModelInfo struct {
		ID         string `json:"id"`
		ProviderID string `json:"provider_id"`
	}
	var result []ModelInfo
	for _, m := range models {
		result = append(result, ModelInfo{ID: m.ID, ProviderID: m.ProviderID})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}
