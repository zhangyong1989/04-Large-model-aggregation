package model

import "time"

// SemanticCache 语义缓存条目
type SemanticCache struct {
	ID           int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Model        string    `json:"model" gorm:"size:64;not null"`
	PromptHash   string    `json:"prompt_hash" gorm:"size:64;not null;index"`
	PromptText   string    `json:"prompt_text" gorm:"type:text;not null"`
	Embedding    string    `json:"-" gorm:"type:vector(1536)"`
	ResponseBody string    `json:"response_body" gorm:"type:text;not null"`
	TokenCount   int       `json:"token_count" gorm:"default:0"`
	HitCount     int       `json:"hit_count" gorm:"default:0"`
	TTLExpiresAt time.Time `json:"ttl_expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SemanticCache) TableName() string { return "semantic_cache" }
