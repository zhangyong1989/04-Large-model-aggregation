package handler

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"llm-gateway/internal/middleware"
	bizerr "llm-gateway/internal/pkg/errors"
	"llm-gateway/internal/pkg/resp"
	"llm-gateway/internal/provider"
	"llm-gateway/internal/service"
	"llm-gateway/internal/stream"
)

type ChatHandler struct {
	chatSvc *service.ChatService
	logger  *zap.Logger
}

func NewChatHandler(chatSvc *service.ChatService, logger *zap.Logger) *ChatHandler {
	return &ChatHandler{chatSvc: chatSvc, logger: logger}
}

func (h *ChatHandler) ChatCompletion(c *gin.Context) {
	var req provider.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.Err(c, bizerr.New(http.StatusBadRequest, "400", "invalid_request_error", err.Error()))
		return
	}

	if req.Model == "" {
		resp.Err(c, bizerr.New(http.StatusBadRequest, "400", "invalid_request_error", "model is required"))
		return
	}

	tenant := middleware.GetTenant(c)
	apiKey := middleware.GetApiKey(c)

	if req.Stream {
		h.handleStream(c, &req, tenant.ID, apiKey.ID)
		return
	}

	// Phase 3: 预算降级处理
	if degradeModel := middleware.GetDegradeModel(c); degradeModel != "" {
		h.logger.Info("budget degrade",
			zap.String("original", req.Model),
			zap.String("degrade_to", degradeModel))
		req.Model = degradeModel
	}

	result, err := h.chatSvc.ChatCompletion(c.Request.Context(), &req, tenant.ID, apiKey.ID, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		h.logger.Error("chat completion failed", zap.Error(err))
		resp.Err(c, bizerr.ErrProviderFailed)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *ChatHandler) handleStream(c *gin.Context, req *provider.ChatRequest, tenantID, apiKeyID int64) {
	// Phase 3: 预算降级处理
	if degradeModel := middleware.GetDegradeModel(c); degradeModel != "" {
		h.logger.Info("budget degrade (stream)",
			zap.String("original", req.Model),
			zap.String("degrade_to", degradeModel))
		req.Model = degradeModel
	}

	eventCh, err := h.chatSvc.ChatCompletionStream(c.Request.Context(), req, tenantID, apiKeyID, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		h.logger.Error("stream start failed", zap.Error(err))
		resp.Err(c, bizerr.ErrProviderFailed)
		return
	}

	writer, err := stream.NewSSEWriter(c.Writer)
	if err != nil {
		h.logger.Error("sse writer init failed", zap.Error(err))
		resp.Err(c, bizerr.ErrInternal)
		return
	}

	ctx := c.Request.Context()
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
					h.logger.Warn("write chunk failed", zap.Error(err))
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
