package repo

import (
	"time"

	"gorm.io/gorm"

	"llm-gateway/internal/model"
)

// AdminUserRepo 管理员用户仓库
type AdminUserRepo struct {
	db *gorm.DB
}

func NewAdminUserRepo(db *gorm.DB) *AdminUserRepo {
	return &AdminUserRepo{db: db}
}

func (r *AdminUserRepo) FindByUsername(username string) (*model.AdminUser, error) {
	var user model.AdminUser
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AdminUserRepo) FindByID(id int64) (*model.AdminUser, error) {
	var user model.AdminUser
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AdminUserRepo) Create(user *model.AdminUser) error {
	return r.db.Create(user).Error
}

func (r *AdminUserRepo) Update(user *model.AdminUser) error {
	return r.db.Save(user).Error
}

func (r *AdminUserRepo) Delete(id int64) error {
	return r.db.Delete(&model.AdminUser{}, id).Error
}

func (r *AdminUserRepo) List() ([]model.AdminUser, error) {
	var list []model.AdminUser
	if err := r.db.Order("created_at ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *AdminUserRepo) UpdateLastLogin(id int64) error {
	now := time.Now()
	return r.db.Model(&model.AdminUser{}).Where("id = ?", id).Update("last_login_at", now).Error
}

// ContentFilterRepo 内容过滤规则仓库
type ContentFilterRepo struct {
	db *gorm.DB
}

func NewContentFilterRepo(db *gorm.DB) *ContentFilterRepo {
	return &ContentFilterRepo{db: db}
}

func (r *ContentFilterRepo) ListEnabled() ([]model.ContentFilterRule, error) {
	var list []model.ContentFilterRule
	if err := r.db.Where("enabled = TRUE").Order("severity DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ContentFilterRepo) List() ([]model.ContentFilterRule, error) {
	var list []model.ContentFilterRule
	if err := r.db.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ContentFilterRepo) Create(rule *model.ContentFilterRule) error {
	return r.db.Create(rule).Error
}

func (r *ContentFilterRepo) Update(rule *model.ContentFilterRule) error {
	return r.db.Save(rule).Error
}

func (r *ContentFilterRepo) Delete(id int64) error {
	return r.db.Delete(&model.ContentFilterRule{}, id).Error
}

func (r *ContentFilterRepo) IncrementHitCount(id int64) error {
	return r.db.Model(&model.ContentFilterRule{}).Where("id = ?", id).
		UpdateColumn("hit_count", gorm.Expr("hit_count + 1")).Error
}

// WebhookConfigRepo Webhook 配置仓库
type WebhookConfigRepo struct {
	db *gorm.DB
}

func NewWebhookConfigRepo(db *gorm.DB) *WebhookConfigRepo {
	return &WebhookConfigRepo{db: db}
}

func (r *WebhookConfigRepo) ListEnabled() ([]model.WebhookConfig, error) {
	var list []model.WebhookConfig
	if err := r.db.Where("enabled = TRUE").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *WebhookConfigRepo) List() ([]model.WebhookConfig, error) {
	var list []model.WebhookConfig
	if err := r.db.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *WebhookConfigRepo) Create(cfg *model.WebhookConfig) error {
	return r.db.Create(cfg).Error
}

func (r *WebhookConfigRepo) Update(cfg *model.WebhookConfig) error {
	return r.db.Save(cfg).Error
}

func (r *WebhookConfigRepo) Delete(id int64) error {
	return r.db.Delete(&model.WebhookConfig{}, id).Error
}

func (r *WebhookConfigRepo) RecordTrigger(id int64) error {
	now := time.Now()
	return r.db.Model(&model.WebhookConfig{}).Where("id = ?", id).
		Updates(map[string]interface{}{"last_triggered": now, "failure_count": 0}).Error
}

func (r *WebhookConfigRepo) RecordFailure(id int64) error {
	return r.db.Model(&model.WebhookConfig{}).Where("id = ?", id).
		UpdateColumn("failure_count", gorm.Expr("failure_count + 1")).Error
}

// AuditLogRepo 审计日志仓库
type AuditLogRepo struct {
	db *gorm.DB
}

func NewAuditLogRepo(db *gorm.DB) *AuditLogRepo {
	return &AuditLogRepo{db: db}
}

func (r *AuditLogRepo) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepo) List(page, pageSize int, action, resourceType, source, severity string) ([]model.AuditLog, int64, error) {
	var list []model.AuditLog
	var total int64

	q := r.db.Model(&model.AuditLog{})
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if resourceType != "" {
		q = q.Where("resource_type = ?", resourceType)
	}
	if source != "" {
		q = q.Where("source = ?", source)
	}
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	q.Count(&total)

	offset := (page - 1) * pageSize
	if err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
