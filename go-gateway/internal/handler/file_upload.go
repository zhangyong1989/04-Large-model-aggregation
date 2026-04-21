package handler

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"llm-gateway/internal/pkg/multimodal"
)

// FileUploadHandler 文件上传处理
// 接收图片文件，返回 data URI 供后续 chat 请求引用
type FileUploadHandler struct {
	maxFileSize int64 // 最大文件大小 (字节)
}

func NewFileUploadHandler(maxFileSize int64) *FileUploadHandler {
	if maxFileSize <= 0 {
		maxFileSize = 20 * 1024 * 1024 // 20MB
	}
	return &FileUploadHandler{maxFileSize: maxFileSize}
}

// Upload POST /v1/files/upload
// 接受 multipart/form-data，字段名 "file"
// 返回: { "url": "data:image/jpeg;base64,...", "mime_type": "image/jpeg", "size": 12345 }
func (h *FileUploadHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{"message": "file field required", "type": "invalid_request_error"},
		})
		return
	}
	defer file.Close()

	if header.Size > h.maxFileSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": map[string]string{
				"message": fmt.Sprintf("file too large: %d bytes (max %d)", header.Size, h.maxFileSize),
				"type":    "invalid_request_error",
			},
		})
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, h.maxFileSize+1))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": map[string]string{"message": "failed to read file", "type": "server_error"},
		})
		return
	}

	if int64(len(data)) > h.maxFileSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": map[string]string{"message": "file too large", "type": "invalid_request_error"},
		})
		return
	}

	// 检测 MIME 类型
	mime := multimodal.DetectMIME(data)
	if !multimodal.IsAllowedMIME(mime) {
		// fallback: 用 header 的 Content-Type
		mime = header.Header.Get("Content-Type")
		if !multimodal.IsAllowedMIME(mime) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": map[string]string{
					"message": fmt.Sprintf("unsupported file type: %s", mime),
					"type":    "invalid_request_error",
				},
			})
			return
		}
	}

	// 生成 data URI
	encoded := base64.StdEncoding.EncodeToString(data)
	dataURI := fmt.Sprintf("data:%s;base64,%s", mime, encoded)

	c.JSON(http.StatusOK, gin.H{
		"id":         fmt.Sprintf("file-%d", time.Now().UnixNano()),
		"object":     "file",
		"url":        dataURI,
		"mime_type":  mime,
		"size":       len(data),
		"filename":   header.Filename,
		"created_at": time.Now().Unix(),
	})
}

// FromURL POST /v1/files/from-url
// 从远程 URL 获取图片并返回 data URI
// Body: { "url": "https://..." }
func (h *FileUploadHandler) FromURL(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{"message": "url field required", "type": "invalid_request_error"},
		})
		return
	}

	img, err := multimodal.ParseImageURL(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": map[string]string{"message": err.Error(), "type": "invalid_request_error"},
		})
		return
	}

	dataURI := fmt.Sprintf("data:%s;base64,%s", img.MimeType, img.Base64)

	c.JSON(http.StatusOK, gin.H{
		"id":         fmt.Sprintf("file-%d", time.Now().UnixNano()),
		"object":     "file",
		"url":        dataURI,
		"mime_type":  img.MimeType,
		"size":       len(img.Data),
		"source_url": req.URL,
		"created_at": time.Now().Unix(),
	})
}
