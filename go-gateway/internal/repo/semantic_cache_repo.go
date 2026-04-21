package repo

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"llm-gateway/internal/model"
)

type SemanticCacheRepo struct {
	db *gorm.DB
}

func NewSemanticCacheRepo(db *gorm.DB) *SemanticCacheRepo {
	return &SemanticCacheRepo{db: db}
}

// FindByHash 精确匹配 prompt hash
func (r *SemanticCacheRepo) FindByHash(modelID, promptHash string) (*model.SemanticCache, error) {
	var entry model.SemanticCache
	err := r.db.Where("model = ? AND prompt_hash = ? AND ttl_expires_at > NOW()", modelID, promptHash).
		First(&entry).Error
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// FindBySimilarity 向量相似度搜索 (pgvector cosine distance)
func (r *SemanticCacheRepo) FindBySimilarity(modelID string, embedding []float32, threshold float64) (*model.SemanticCache, error) {
	var entry model.SemanticCache
	embStr := formatEmbedding(embedding)

	err := r.db.Raw(`
		SELECT id, model, prompt_hash, prompt_text, response_body, token_count, hit_count, ttl_expires_at, created_at, updated_at
		FROM semantic_cache
		WHERE model = ?
		  AND ttl_expires_at > NOW()
		  AND 1 - (embedding <=> ?::vector) >= ?
		ORDER BY embedding <=> ?::vector
		LIMIT 1
	`, modelID, embStr, threshold, embStr).Scan(&entry).Error

	if err != nil {
		return nil, err
	}
	if entry.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &entry, nil
}

// Create 创建缓存条目
func (r *SemanticCacheRepo) Create(entry *model.SemanticCache, embedding []float32) error {
	embStr := formatEmbedding(embedding)
	return r.db.Exec(`
		INSERT INTO semantic_cache (model, prompt_hash, prompt_text, embedding, response_body, token_count, ttl_expires_at)
		VALUES (?, ?, ?, ?::vector, ?, ?, ?)
	`, entry.Model, entry.PromptHash, entry.PromptText, embStr, entry.ResponseBody, entry.TokenCount, entry.TTLExpiresAt).Error
}

// IncrementHitCount 增加命中计数
func (r *SemanticCacheRepo) IncrementHitCount(id int64) error {
	return r.db.Model(&model.SemanticCache{}).Where("id = ?", id).
		UpdateColumn("hit_count", gorm.Expr("hit_count + 1")).Error
}

// CleanExpired 清理过期条目
func (r *SemanticCacheRepo) CleanExpired() (int64, error) {
	result := r.db.Where("ttl_expires_at < NOW()").Delete(&model.SemanticCache{})
	return result.RowsAffected, result.Error
}

// Stats 缓存统计
func (r *SemanticCacheRepo) Stats() (total int64, totalHits int64, err error) {
	r.db.Model(&model.SemanticCache{}).Where("ttl_expires_at > NOW()").Count(&total)
	r.db.Model(&model.SemanticCache{}).Where("ttl_expires_at > NOW()").
		Select("COALESCE(SUM(hit_count), 0)").Scan(&totalHits)
	return
}

// DeleteByModel 删除指定模型的缓存
func (r *SemanticCacheRepo) DeleteByModel(modelID string) error {
	return r.db.Where("model = ?", modelID).Delete(&model.SemanticCache{}).Error
}

// Purge 清空所有缓存
func (r *SemanticCacheRepo) Purge() error {
	return r.db.Where("1=1").Delete(&model.SemanticCache{}).Error
}

// formatEmbedding 格式化 embedding 为 pgvector 字符串格式
func formatEmbedding(embedding []float32) string {
	if len(embedding) == 0 {
		return "[" + repeatZeros(1536) + "]"
	}
	s := "["
	for i, v := range embedding {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%.8f", v)
	}
	s += "]"
	return s
}

func repeatZeros(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			s += ","
		}
		s += "0"
	}
	return s
}

// SetTTL helper
func SetCacheTTL(ttlSeconds int) time.Time {
	return time.Now().Add(time.Duration(ttlSeconds) * time.Second)
}
