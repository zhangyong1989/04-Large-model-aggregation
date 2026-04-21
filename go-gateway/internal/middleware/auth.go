package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"llm-gateway/internal/model"
	"llm-gateway/internal/pkg/crypto"
	bizerr "llm-gateway/internal/pkg/errors"
	"llm-gateway/internal/pkg/resp"
)

const (
	ContextKeyTenant = "tenant"
	ContextKeyApiKey = "api_key"
)

func Auth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := extractBearerToken(c)
		if raw == "" {
			resp.Err(c, bizerr.ErrUnauthorized)
			return
		}

		hash := crypto.HashKey(raw)

		var key model.ApiKey
		if err := db.Where("key_hash = ?", hash).First(&key).Error; err != nil {
			resp.Err(c, bizerr.ErrUnauthorized)
			return
		}

		if key.Status != 1 {
			resp.Err(c, bizerr.ErrKeyDisabled)
			return
		}
		if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
			resp.Err(c, bizerr.ErrKeyExpired)
			return
		}

		var tenant model.Tenant
		if err := db.First(&tenant, key.TenantID).Error; err != nil {
			resp.Err(c, bizerr.ErrUnauthorized)
			return
		}
		if tenant.Status != 1 {
			resp.Err(c, bizerr.ErrTenantSuspended)
			return
		}

		// 异步更新 last_used_at
		go func() {
			db.Model(&model.ApiKey{}).Where("id = ?", key.ID).
				Update("last_used_at", time.Now())
		}()

		c.Set(ContextKeyTenant, &tenant)
		c.Set(ContextKeyApiKey, &key)
		c.Next()
	}
}

func GetTenant(c *gin.Context) *model.Tenant {
	v, _ := c.Get(ContextKeyTenant)
	t, _ := v.(*model.Tenant)
	return t
}

func GetApiKey(c *gin.Context) *model.ApiKey {
	v, _ := c.Get(ContextKeyApiKey)
	k, _ := v.(*model.ApiKey)
	return k
}

// GetTenantStrategy 从 context 获取租户路由策略
func GetTenantStrategy(ctx context.Context) string {
	if gc, ok := ctx.(*gin.Context); ok {
		if tenant := GetTenant(gc); tenant != nil {
			return tenant.RouteStrategy
		}
	}
	return ""
}

func extractBearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	// 也支持 query 参数 (方便 curl 测试)
	if key := c.Query("api_key"); key != "" {
		return key
	}
	return ""
}

// SkipAuth 不需要认证的路径
func SkipAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/healthz" || path == "/readyz" || path == "/metrics" {
			c.Next()
			return
		}
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
	}
}
