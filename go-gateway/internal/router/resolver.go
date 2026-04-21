package router

import (
	"encoding/json"
	"fmt"
	"strings"

	"llm-gateway/internal/config"
	"llm-gateway/internal/model"
	"llm-gateway/internal/repo"
)

// Candidate 路由候选项
type Candidate struct {
	Model    *model.Model
	Provider *model.Provider
}

// Resolver 模型解析器：别名、等价组、精确/模糊匹配
type Resolver struct {
	modelRepo    *repo.ModelRepo
	providerRepo *repo.ProviderRepo
	aliases      map[string]config.Alias
	equivGroups  map[string][]string
}

func NewResolver(
	modelRepo *repo.ModelRepo,
	providerRepo *repo.ProviderRepo,
	aliases map[string]config.Alias,
	equivGroups map[string][]string,
) *Resolver {
	return &Resolver{
		modelRepo:    modelRepo,
		providerRepo: providerRepo,
		aliases:      aliases,
		equivGroups:  equivGroups,
	}
}

// Resolve 解析 model 字段，返回候选列表
// 支持: 精确匹配、别名(gpt4→gpt-4o)、智能别名(best/cheapest/fastest)、provider指定(gpt-4o@azure)
func (r *Resolver) Resolve(modelID string) ([]Candidate, string, error) {
	// 1. 检查是否指定了 provider (model@provider 语法)
	requestedModel, forcedProvider := parseModelProvider(modelID)

	// 2. 别名解析
	if alias, ok := r.aliases[requestedModel]; ok {
		candidates, err := r.resolveAliasCandidates(alias.Candidates, forcedProvider)
		if err != nil {
			return nil, "", err
		}
		strategy := alias.Strategy
		if strategy == "" {
			strategy = "balanced"
		}
		return candidates, strategy, nil
	}

	// 3. 精确匹配
	candidates, err := r.resolveExact(requestedModel, forcedProvider)
	if err == nil && len(candidates) > 0 {
		return candidates, "", nil
	}

	// 4. 等价组查找：如果模型属于某个等价组，返回组内所有模型
	for _, group := range r.equivGroups {
		for _, mid := range group {
			if mid == requestedModel {
				candidates, err := r.resolveAliasCandidates(group, forcedProvider)
				if err == nil && len(candidates) > 0 {
					return candidates, "", nil
				}
			}
		}
	}

	return nil, "", fmt.Errorf("model %q not found", modelID)
}

// resolveExact 精确匹配模型（同一模型可能有多个供应商提供）
func (r *Resolver) resolveExact(modelID string, forcedProvider string) ([]Candidate, error) {
	// 查找所有提供此模型的记录
	m, err := r.modelRepo.FindByModelID(modelID)
	if err != nil {
		return nil, err
	}

	p, err := r.providerRepo.FindByID(m.ProviderID)
	if err != nil {
		return nil, err
	}

	if forcedProvider != "" && p.ID != forcedProvider && p.Name != forcedProvider {
		return nil, fmt.Errorf("model %q not available on provider %q", modelID, forcedProvider)
	}

	return []Candidate{{Model: m, Provider: p}}, nil
}

// resolveAliasCandidates 解析别名候选列表
func (r *Resolver) resolveAliasCandidates(modelIDs []string, forcedProvider string) ([]Candidate, error) {
	var candidates []Candidate
	for _, mid := range modelIDs {
		m, err := r.modelRepo.FindByModelID(mid)
		if err != nil {
			continue
		}
		p, err := r.providerRepo.FindByID(m.ProviderID)
		if err != nil {
			continue
		}
		if forcedProvider != "" && p.ID != forcedProvider && p.Name != forcedProvider {
			continue
		}
		candidates = append(candidates, Candidate{Model: m, Provider: p})
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no available candidates found")
	}
	return candidates, nil
}

// parseModelProvider 解析 "model@provider" 语法
func parseModelProvider(raw string) (modelID, providerID string) {
	if idx := strings.Index(raw, "@"); idx > 0 {
		return raw[:idx], raw[idx+1:]
	}
	return raw, ""
}

// ParseCapabilities 解析模型能力 JSON
func ParseCapabilities(capJSON string) map[string]bool {
	caps := make(map[string]bool)
	if capJSON == "" || capJSON == "{}" {
		return caps
	}
	_ = json.Unmarshal([]byte(capJSON), &caps)
	return caps
}
