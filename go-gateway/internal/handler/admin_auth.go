package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"llm-gateway/internal/middleware"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
	"llm-gateway/internal/service"
)

type AdminAuthHandler struct {
	userRepo   *repo.AdminUserRepo
	auditRepo  *repo.AuditLogRepo
	jwtSecret  string
	expireHour int
	loginGuard *service.LoginGuard
	rdb        *redis.Client
}

func NewAdminAuthHandler(userRepo *repo.AdminUserRepo, auditRepo *repo.AuditLogRepo, jwtSecret string, expireHour int) *AdminAuthHandler {
	return &AdminAuthHandler{
		userRepo:   userRepo,
		auditRepo:  auditRepo,
		jwtSecret:  jwtSecret,
		expireHour: expireHour,
	}
}

// SetLoginGuard 设置登录防护（可选）
func (h *AdminAuthHandler) SetLoginGuard(g *service.LoginGuard) {
	h.loginGuard = g
}

// SetRedis 设置 Redis（用于 Token 黑名单）
func (h *AdminAuthHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

// Login 管理员登录
func (h *AdminAuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	clientIP := c.ClientIP()

	// 登录防暴力破解检查
	if h.loginGuard != nil {
		allowed, reason := h.loginGuard.CheckAllowed(ctx, req.Username, clientIP)
		if !allowed {
			h.writeAudit(0, "login_blocked", "", "", clientIP)
			c.JSON(http.StatusTooManyRequests, gin.H{"error": reason})
			return
		}
	}

	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil {
		if h.loginGuard != nil {
			h.loginGuard.RecordFailure(ctx, req.Username, clientIP)
		}
		h.writeAudit(0, "login_failed", "", req.Username, clientIP)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}
	if user.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "account disabled"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		if h.loginGuard != nil {
			h.loginGuard.RecordFailure(ctx, req.Username, clientIP)
		}
		h.writeAudit(user.ID, "login_failed", "", "", clientIP)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	// 登录成功
	if h.loginGuard != nil {
		h.loginGuard.RecordSuccess(ctx, req.Username, clientIP)
	}

	token, err := middleware.GenerateJWT(h.jwtSecret, h.expireHour, user.ID, user.Username, user.Role, user.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate token failed"})
		return
	}

	// 生成 Refresh Token（有效期 7 天）
	refreshToken, err := middleware.GenerateJWT(h.jwtSecret, 24*7, user.ID, user.Username, user.Role, user.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate refresh token failed"})
		return
	}

	h.userRepo.UpdateLastLogin(user.ID)
	h.writeAudit(user.ID, "login", "", "", clientIP)

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"refresh_token": refreshToken,
		"expires_in":    h.expireHour * 3600,
		"user": gin.H{
			"id":           user.ID,
			"username":     user.Username,
			"display_name": user.DisplayName,
			"role":         user.Role,
		},
	})
}

// GetCurrentUser 获取当前用户信息
func (h *AdminAuthHandler) GetCurrentUser(c *gin.Context) {
	userID := middleware.GetAdminUserID(c)
	if userID == 0 {
		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{
				"id":       0,
				"username": "admin",
				"role":     "super_admin",
			},
		})
		return
	}

	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":           user.ID,
			"username":     user.Username,
			"display_name": user.DisplayName,
			"role":         user.Role,
			"last_login":   user.LastLoginAt,
		},
	})
}

// ListUsers 用户列表 (仅 admin)
func (h *AdminAuthHandler) ListUsers(c *gin.Context) {
	users, err := h.userRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

// CreateUser 创建用户 (仅 admin)
func (h *AdminAuthHandler) CreateUser(c *gin.Context) {
	var req struct {
		Username    string `json:"username" binding:"required"`
		Password    string `json:"password" binding:"required"`
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "hash password failed"})
		return
	}

	role := req.Role
	if role == "" {
		role = model.RoleViewer
	}

	user := &model.AdminUser{
		Username:     req.Username,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		Role:         role,
	}

	if err := h.userRepo.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.writeAudit(middleware.GetAdminUserID(c), "create_user", "admin_user", strconv.FormatInt(user.ID, 10), c.ClientIP())

	c.JSON(http.StatusCreated, gin.H{"data": user})
}

// UpdateUser 更新用户
func (h *AdminAuthHandler) UpdateUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	user, err := h.userRepo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var req struct {
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
		Password    string `json:"password"`
		Status      *int16 `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.DisplayName != "" {
		user.DisplayName = req.DisplayName
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.Password != "" {
		hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		user.PasswordHash = string(hash)
	}
	if req.Status != nil {
		user.Status = *req.Status
	}

	if err := h.userRepo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.writeAudit(middleware.GetAdminUserID(c), "update_user", "admin_user", strconv.FormatInt(id, 10), c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"data": user})
}

// DeleteUser 删除用户
func (h *AdminAuthHandler) DeleteUser(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.userRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.writeAudit(middleware.GetAdminUserID(c), "delete_user", "admin_user", strconv.FormatInt(id, 10), c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ChangePassword 修改密码
func (h *AdminAuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetAdminUserID(c)
	if userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "static token users cannot change password"})
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "old password incorrect"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	user.PasswordHash = string(hash)

	if err := h.userRepo.Update(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed"})
}

// RefreshToken 刷新 Access Token
func (h *AdminAuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查 refresh token 是否在黑名单中
	if h.isTokenBlacklisted(c.Request.Context(), req.RefreshToken) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
		return
	}

	claims, err := middleware.ParseJWT(h.jwtSecret, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}

	// 确认用户仍然有效
	user, err := h.userRepo.FindByID(claims.UserID)
	if err != nil || user.Status != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user account invalid"})
		return
	}

	// 生成新的 access token
	newToken, err := middleware.GenerateJWT(h.jwtSecret, h.expireHour, user.ID, user.Username, user.Role, user.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate token failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      newToken,
		"expires_in": h.expireHour * 3600,
	})
}

// Logout 注销 Token
func (h *AdminAuthHandler) Logout(c *gin.Context) {
	tokenStr := middleware.ExtractBearerToken(c)
	if tokenStr == "" {
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
		return
	}

	// 将当前 token 加入黑名单
	h.blacklistToken(c.Request.Context(), tokenStr)

	// 如果请求体中包含 refresh_token，也加入黑名单
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if c.ShouldBindJSON(&req) == nil && req.RefreshToken != "" {
		h.blacklistToken(c.Request.Context(), req.RefreshToken)
	}

	userID := middleware.GetAdminUserID(c)
	h.writeAudit(userID, "logout", "", "", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// blacklistToken 将 token 加入 Redis 黑名单
func (h *AdminAuthHandler) blacklistToken(ctx context.Context, tokenStr string) {
	if h.rdb == nil {
		return
	}
	claims, err := middleware.ParseJWT(h.jwtSecret, tokenStr)
	if err != nil {
		return
	}
	// TTL = token 剩余有效期
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return
	}
	key := fmt.Sprintf("jwt:blacklist:%s", tokenStr)
	h.rdb.Set(ctx, key, "1", ttl)
}

// isTokenBlacklisted 检查 token 是否在黑名单
func (h *AdminAuthHandler) isTokenBlacklisted(ctx context.Context, tokenStr string) bool {
	if h.rdb == nil {
		return false
	}
	key := fmt.Sprintf("jwt:blacklist:%s", tokenStr)
	return h.rdb.Exists(ctx, key).Val() > 0
}

func (h *AdminAuthHandler) writeAudit(userID int64, action, resourceType, resourceID, ip string) {
	if h.auditRepo == nil {
		return
	}
	detail, _ := json.Marshal(map[string]string{"resource_type": resourceType, "resource_id": resourceID})
	h.auditRepo.Create(&model.AuditLog{
		AdminUserID:  userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Detail:       string(detail),
		IPAddress:    ip,
	})
}
