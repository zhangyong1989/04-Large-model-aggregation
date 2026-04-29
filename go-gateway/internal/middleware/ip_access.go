package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// compiledIPRule 编译后的 IP 规则
type compiledIPRule struct {
	rule    model.IPRule
	network *net.IPNet // CIDR 解析结果
	ip      net.IP     // 单 IP 解析结果
}

// IPAccessMiddleware IP 访问控制中间件
type IPAccessMiddleware struct {
	repo   *repo.IPRuleRepo
	logger *zap.Logger

	mu          sync.RWMutex
	globalDeny  []compiledIPRule
	globalAllow []compiledIPRule
	tenantRules map[int64][]compiledIPRule // tenant_id → rules
	lastRefresh time.Time
	refreshTTL  time.Duration
}

func NewIPAccessMiddleware(ipRepo *repo.IPRuleRepo, logger *zap.Logger) *IPAccessMiddleware {
	m := &IPAccessMiddleware{
		repo:        ipRepo,
		logger:      logger,
		tenantRules: make(map[int64][]compiledIPRule),
		refreshTTL:  60 * time.Second,
	}
	m.Refresh()
	return m
}

// Refresh 从数据库刷新规则缓存
func (m *IPAccessMiddleware) Refresh() {
	rules, err := m.repo.ListEnabled()
	if err != nil {
		m.logger.Error("load ip rules", zap.Error(err))
		return
	}

	var globalDeny, globalAllow []compiledIPRule
	tenantRules := make(map[int64][]compiledIPRule)

	for _, rule := range rules {
		cr := compileIPRule(rule)
		if rule.TenantID == nil {
			if rule.RuleType == "deny" {
				globalDeny = append(globalDeny, cr)
			} else {
				globalAllow = append(globalAllow, cr)
			}
		} else {
			tenantRules[*rule.TenantID] = append(tenantRules[*rule.TenantID], cr)
		}
	}

	m.mu.Lock()
	m.globalDeny = globalDeny
	m.globalAllow = globalAllow
	m.tenantRules = tenantRules
	m.lastRefresh = time.Now()
	m.mu.Unlock()

	m.logger.Info("ip rules refreshed",
		zap.Int("global_deny", len(globalDeny)),
		zap.Int("global_allow", len(globalAllow)),
		zap.Int("tenants", len(tenantRules)))
}

func compileIPRule(rule model.IPRule) compiledIPRule {
	cr := compiledIPRule{rule: rule}
	// 尝试解析为 CIDR
	_, network, err := net.ParseCIDR(rule.IPPattern)
	if err == nil {
		cr.network = network
		return cr
	}
	// 尝试解析为单 IP
	cr.ip = net.ParseIP(rule.IPPattern)
	return cr
}

func (cr *compiledIPRule) matches(ip net.IP) bool {
	if cr.network != nil {
		return cr.network.Contains(ip)
	}
	if cr.ip != nil {
		return cr.ip.Equal(ip)
	}
	return false
}

// Middleware 返回 Gin 中间件（全局级别，Auth 之前执行）
func (m *IPAccessMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 定期刷新缓存
		m.mu.RLock()
		needRefresh := time.Since(m.lastRefresh) > m.refreshTTL
		m.mu.RUnlock()
		if needRefresh {
			go m.Refresh()
		}

		clientIP := net.ParseIP(c.ClientIP())
		if clientIP == nil {
			c.Next()
			return
		}

		m.mu.RLock()
		defer m.mu.RUnlock()

		// 1. 全局黑名单
		for i := range m.globalDeny {
			if m.globalDeny[i].matches(clientIP) {
				go m.repo.IncrementHitCount(m.globalDeny[i].rule.ID)
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": gin.H{"message": "Access denied by IP policy", "type": "ip_blocked"},
				})
				return
			}
		}

		c.Next()
	}
}

// TenantMiddleware 租户级 IP 检查（Auth 之后执行，需要 tenant 上下文）
func (m *IPAccessMiddleware) TenantMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant := GetTenant(c)
		if tenant == nil {
			c.Next()
			return
		}

		clientIP := net.ParseIP(c.ClientIP())
		if clientIP == nil {
			c.Next()
			return
		}

		m.mu.RLock()
		rules, exists := m.tenantRules[tenant.ID]
		m.mu.RUnlock()

		if !exists || len(rules) == 0 {
			c.Next()
			return
		}

		// 检查租户是否配置了白名单模式
		hasAllow := false
		for i := range rules {
			if rules[i].rule.RuleType == "allow" {
				hasAllow = true
				break
			}
		}

		if hasAllow {
			// 白名单模式：只允许名单中的 IP
			allowed := false
			for i := range rules {
				if rules[i].rule.RuleType == "allow" && rules[i].matches(clientIP) {
					allowed = true
					go m.repo.IncrementHitCount(rules[i].rule.ID)
					break
				}
			}
			if !allowed {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": gin.H{"message": "IP not in tenant allowlist", "type": "ip_blocked"},
				})
				return
			}
		} else {
			// 黑名单模式：拒绝名单中的 IP
			for i := range rules {
				if rules[i].rule.RuleType == "deny" && rules[i].matches(clientIP) {
					go m.repo.IncrementHitCount(rules[i].rule.ID)
					c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
						"error": gin.H{"message": "Access denied by tenant IP policy", "type": "ip_blocked"},
					})
					return
				}
			}
		}

		c.Next()
	}
}
