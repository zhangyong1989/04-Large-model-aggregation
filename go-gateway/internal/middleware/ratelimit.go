package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"llm-gateway/internal/config"
)

type RateLimiter struct {
	rdb    *redis.Client
	config *config.RateLimitConfig
}

func NewRateLimiter(rdb *redis.Client, cfg *config.RateLimitConfig) *RateLimiter {
	return &RateLimiter{rdb: rdb, config: cfg}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant := GetTenant(c)
		apiKey := GetApiKey(c)
		if tenant == nil || apiKey == nil {
			c.Next()
			return
		}

		checks := []struct {
			key    string
			limit  int
			window time.Duration
		}{
			{key: "rl:global", limit: rl.config.GlobalRPM, window: time.Minute},
			{key: fmt.Sprintf("rl:tenant:%d", tenant.ID), limit: tenant.RateLimitRPM, window: time.Minute},
			{key: fmt.Sprintf("rl:key:%d", apiKey.ID), limit: apiKey.RateLimitRPM, window: time.Minute},
		}

		for _, check := range checks {
			if check.limit <= 0 {
				continue
			}
			allowed, err := rl.slidingWindowCheck(c, check.key, check.limit, check.window)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError,
					gin.H{"error": map[string]any{"message": "rate limit check failed", "type": "server_error"}})
				return
			}
			if !allowed {
				c.Header("Retry-After", "60")
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"error": map[string]any{
						"message": "Rate limit exceeded",
						"type":    "rate_limit_error",
					},
				})
				return
			}
		}

		c.Next()
	}
}

func (rl *RateLimiter) slidingWindowCheck(c *gin.Context, key string, limit int, window time.Duration) (bool, error) {
	ctx := c.Request.Context()
	now := time.Now().UnixMilli()
	windowStart := now - window.Milliseconds()

	pipe := rl.rdb.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
	countCmd := pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: fmt.Sprintf("%d:%d", now, c.Writer.Size())})
	pipe.Expire(ctx, key, window+time.Second)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}

	return countCmd.Val() < int64(limit), nil
}
