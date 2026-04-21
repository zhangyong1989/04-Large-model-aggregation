package multimodal

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 支持的 MIME 类型白名单
var allowedMIME = map[string]bool{
	"image/jpeg":    true,
	"image/png":     true,
	"image/gif":     true,
	"image/webp":    true,
	"image/bmp":     true,
	"image/svg+xml": true,
}

// ImageData 解析后的图片数据
type ImageData struct {
	MimeType  string
	Data      []byte
	Base64    string
	IsURL     bool
	SourceURL string
}

// ParseImageURL 解析图片 URL，支持:
//   - data URI: data:image/jpeg;base64,/9j/4AAQ...
//   - HTTP/HTTPS URL: https://example.com/image.jpg
func ParseImageURL(url string) (*ImageData, error) {
	if strings.HasPrefix(url, "data:") {
		return parseDataURI(url)
	}
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return fetchRemoteImage(url)
	}
	return nil, fmt.Errorf("unsupported image URL scheme: %s", truncate(url, 50))
}

func parseDataURI(uri string) (*ImageData, error) {
	parts := strings.SplitN(uri, ",", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid data URI format")
	}

	header := strings.TrimPrefix(parts[0], "data:")
	encoded := parts[1]

	mime := ""
	headerParts := strings.Split(header, ";")
	if len(headerParts) > 0 {
		mime = headerParts[0]
	}
	if mime == "" {
		mime = "image/jpeg"
	}

	if !allowedMIME[mime] {
		return nil, fmt.Errorf("unsupported MIME type: %s", mime)
	}

	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		data, err = base64.URLEncoding.DecodeString(encoded)
		if err != nil {
			return nil, fmt.Errorf("invalid base64 data: %w", err)
		}
	}

	return &ImageData{
		MimeType: mime,
		Data:     data,
		Base64:   encoded,
	}, nil
}

func fetchRemoteImage(url string) (*ImageData, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch image failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch image returned status %d", resp.StatusCode)
	}

	const maxImageSize = 20 * 1024 * 1024
	limited := io.LimitReader(resp.Body, maxImageSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("read image body: %w", err)
	}
	if len(data) > maxImageSize {
		return nil, fmt.Errorf("image too large: exceeds 20MB limit")
	}

	mime := resp.Header.Get("Content-Type")
	if mime == "" || mime == "application/octet-stream" {
		mime = http.DetectContentType(data)
	}
	if idx := strings.Index(mime, ";"); idx > 0 {
		mime = mime[:idx]
	}
	mime = strings.TrimSpace(mime)

	if !allowedMIME[mime] {
		return nil, fmt.Errorf("unsupported MIME type from URL: %s", mime)
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	return &ImageData{
		MimeType:  mime,
		Data:      data,
		Base64:    encoded,
		IsURL:     true,
		SourceURL: url,
	}, nil
}

// IsAllowedMIME 检查 MIME 类型是否允许
func IsAllowedMIME(mime string) bool {
	return allowedMIME[mime]
}

// DetectMIME 从文件字节检测 MIME 类型
func DetectMIME(data []byte) string {
	return http.DetectContentType(data)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
