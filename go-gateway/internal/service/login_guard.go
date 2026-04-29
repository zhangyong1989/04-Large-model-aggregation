package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"llm-gateway/internal/config"
)

// LoginGuard 登录防暴力破解
type LoginGuard struct {
	rdb            *redis.Client
	maxPerUser     int
	maxPerIP       int
	lockoutMinutes int
	windowMinutes  int
}

func NewLoginGuard(rdb *redis.Client, cfg *config.LoginConfig) *LoginGuard {
	g := &LoginGuard{
		rdb:            rdb,
		maxPerUser:     5,
		maxPerIP:       20,
		lockoutMinutes: 30,
		windowMinutes:  15,
	}
	if cfg != nil {
		if cfg.MaxAttemptsPerUser > 0 {
			g.maxPerUser = cfg.MaxAttemptsPerUser
		}
		if cfg.MaxAttemptsPerIP > 0 {
			g.maxPerIP = cfg.MaxAttemptsPerIP
		}
		if cfg.LockoutMinutes > 0 {
			g.lockoutMinutes = cfg.LockoutMinutes
		}
		if cfg.WindowMinutes > 0 {
			g.windowMinutes = cfg.WindowMinutes
		}
	}
	return g
}

// CheckAllowed 检查是否允许登录尝试，返回 (allowed, reason)
func (g *LoginGuard) CheckAllowed(ctx context.Context, username, ip string) (bool, string) {
	// 检查用户是否被锁定
	lockKey := fmt.Sprintf("login:lock:user:%s", username)
	if g.rdb.Exists(ctx, lockKey).Val() > 0 {
		ttl := g.rdb.TTL(ctx, lockKey).Val()
		return false, fmt.Sprintf("账户已锁定，请 %d 分钟后重试", int(ttl.Minutes())+1)
	}

	// 检查 IP 是否被锁定
	ipLockKey := fmt.Sprintf("login:lock:ip:%s", ip)
	if g.rdb.Exists(ctx, ipLockKey).Val() > 0 {
		ttl := g.rdb.TTL(ctx, ipLockKey).Val()
		return false, fmt.Sprintf("IP 已被临时封锁，请 %d 分钟后重试", int(ttl.Minutes())+1)
	}

	return true, ""
}

// RecordFailure 记录失败尝试
func (g *LoginGuard) RecordFailure(ctx context.Context, username, ip string) {
	window := time.Duration(g.windowMinutes) * time.Minute
	lockout := time.Duration(g.lockoutMinutes) * time.Minute
	now := time.Now()

	// 用户维度：滑动窗口计数
	userKey := fmt.Sprintf("login:fail:user:%s", username)
	g.rdb.ZAdd(ctx, userKey, redis.Z{Score: float64(now.UnixMilli()), Member: now.UnixMilli()})
	g.rdb.ZRemRangeByScore(ctx, userKey, "0", fmt.Sprintf("%d", now.Add(-window).UnixMilli()))
	g.rdb.Expire(ctx, userKey, window+time.Minute)

	count := g.rdb.ZCard(ctx, userKey).Val()
	if count >= int64(g.maxPerUser) {
		lockKey := fmt.Sprintf("login:lock:user:%s", username)
		g.rdb.Set(ctx, lockKey, "locked", lockout)
		g.rdb.Del(ctx, userKey)
	}

	// IP 维度：滑动窗口计数
	ipKey := fmt.Sprintf("login:fail:ip:%s", ip)
	g.rdb.ZAdd(ctx, ipKey, redis.Z{Score: float64(now.UnixMilli()), Member: fmt.Sprintf("%s:%d", username, now.UnixMilli())})
	g.rdb.ZRemRangeByScore(ctx, ipKey, "0", fmt.Sprintf("%d", now.Add(-window).UnixMilli()))
	g.rdb.Expire(ctx, ipKey, window+time.Minute)

	ipCount := g.rdb.ZCard(ctx, ipKey).Val()
	if ipCount >= int64(g.maxPerIP) {
		ipLockKey := fmt.Sprintf("login:lock:ip:%s", ip)
		g.rdb.Set(ctx, ipLockKey, "locked", lockout*2) // IP 锁定时间加倍
		g.rdb.Del(ctx, ipKey)
	}
}

// RecordSuccess 登录成功时清除失败记录
func (g *LoginGuard) RecordSuccess(ctx context.Context, username, ip string) {
	userKey := fmt.Sprintf("login:fail:user:%s", username)
	g.rdb.Del(ctx, userKey)
}

// GetFailureCount 获取当前失败次数（调试 / 审计用）
func (g *LoginGuard) GetFailureCount(ctx context.Context, username string) int64 {
	userKey := fmt.Sprintf("login:fail:user:%s", username)
	now := time.Now()
	window := time.Duration(g.windowMinutes) * time.Minute
	g.rdb.ZRemRangeByScore(ctx, userKey, "0", fmt.Sprintf("%d", now.Add(-window).UnixMilli()))
	return g.rdb.ZCard(ctx, userKey).Val()
}
