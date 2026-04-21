package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"llm-gateway/internal/middleware"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

type AdminAuthHandler struct {
	userRepo  *repo.AdminUserRepo
	auditRepo *repo.AuditLogRepo
	jwtSecret string
	expireHour int
}

func NewAdminAuthHandler(userRepo *repo.AdminUserRepo, auditRepo *repo.AuditLogRepo, jwtSecret string, expireHour int) *AdminAuthHandler {
	return &AdminAuthHandler{
		userRepo:   userRepo,
		auditRepo:  auditRepo,
		jwtSecret:  jwtSecret,
		expireHour: expireHour,
	}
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

	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}
	if user.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "account disabled"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	token, err := middleware.GenerateJWT(h.jwtSecret, h.expireHour, user.ID, user.Username, user.Role, user.DisplayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "generate token failed"})
		return
	}

	h.userRepo.UpdateLastLogin(user.ID)

	// 审计日志
	h.writeAudit(user.ID, "login", "", "", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"token": token,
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
