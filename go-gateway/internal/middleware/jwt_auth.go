package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims JWT 声明
type JWTClaims struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
	jwt.RegisteredClaims
}

// GenerateJWT 生成 JWT Token
func GenerateJWT(secret string, expireHour int, userID int64, username, role, displayName string) (string, error) {
	if expireHour <= 0 {
		expireHour = 24
	}

	claims := JWTClaims{
		UserID:      userID,
		Username:    username,
		Role:        role,
		DisplayName: displayName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "llm-gateway",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseJWT 解析 JWT Token
func ParseJWT(secret, tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

// JWTAuth JWT 认证中间件 (兼容旧 AdminAuth 静态 token)
func JWTAuth(jwtSecret string, adminToken string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractAdminToken(c)
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"message": "Missing authentication token", "type": "authentication_error"},
			})
			return
		}

		// 兼容: 如果是旧的静态 admin token
		if adminToken != "" && tokenStr == adminToken {
			c.Set("admin_user_id", int64(0))
			c.Set("admin_username", "admin")
			c.Set("admin_role", "super_admin")
			c.Next()
			return
		}

		// JWT 认证
		if jwtSecret == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"message": "JWT not configured", "type": "configuration_error"},
			})
			return
		}

		claims, err := ParseJWT(jwtSecret, tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"message": "Invalid or expired token", "type": "authentication_error"},
			})
			return
		}

		c.Set("admin_user_id", claims.UserID)
		c.Set("admin_username", claims.Username)
		c.Set("admin_role", claims.Role)
		c.Next()
	}
}

// RequireRole 角色权限检查中间件
func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]bool)
	for _, r := range roles {
		roleSet[r] = true
	}

	return func(c *gin.Context) {
		role, exists := c.Get("admin_role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"message": "No role found", "type": "permission_error"},
			})
			return
		}

		roleStr, _ := role.(string)
		// super_admin 拥有所有权限
		if roleStr == "super_admin" {
			c.Next()
			return
		}

		if !roleSet[roleStr] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"message": "Insufficient permissions. Required: " + strings.Join(roles, ", "),
					"type":    "permission_error",
				},
			})
			return
		}
		c.Next()
	}
}

// GetAdminUserID 从 context 获取管理员用户 ID
func GetAdminUserID(c *gin.Context) int64 {
	v, _ := c.Get("admin_user_id")
	id, _ := v.(int64)
	return id
}

// GetAdminRole 从 context 获取管理员角色
func GetAdminRole(c *gin.Context) string {
	v, _ := c.Get("admin_role")
	s, _ := v.(string)
	return s
}
