package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"llm-gateway/internal/config"
)

// CORS 创建可配置的 CORS 中间件
func CORS(cfg *config.CORSConfig) gin.HandlerFunc {
	origins := []string{"*"}
	methods := []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	headers := []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"}
	exposeHeaders := []string{"X-Request-ID", "X-RateLimit-Remaining", "Retry-After"}
	allowCred := false
	maxAge := 12 * time.Hour

	if cfg != nil {
		if len(cfg.AllowedOrigins) > 0 {
			origins = cfg.AllowedOrigins
		}
		if len(cfg.AllowedMethods) > 0 {
			methods = cfg.AllowedMethods
		}
		if len(cfg.AllowedHeaders) > 0 {
			headers = cfg.AllowedHeaders
		}
		if len(cfg.ExposeHeaders) > 0 {
			exposeHeaders = cfg.ExposeHeaders
		}
		if cfg.AllowCredentials {
			allowCred = true
		}
		if cfg.MaxAge > 0 {
			maxAge = time.Duration(cfg.MaxAge) * time.Second
		}
	}

	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     methods,
		AllowHeaders:     headers,
		ExposeHeaders:    exposeHeaders,
		AllowCredentials: allowCred,
		MaxAge:           maxAge,
	})
}
