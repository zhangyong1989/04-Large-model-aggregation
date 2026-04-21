package provider

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu        sync.RWMutex
	providers map[string]LLMProvider
}

func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]LLMProvider)}
}

func (r *Registry) Register(name string, p LLMProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[name] = p
}

func (r *Registry) Get(name string) (LLMProvider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %q not registered", name)
	}
	return p, nil
}

func (r *Registry) All() map[string]LLMProvider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]LLMProvider, len(r.providers))
	for k, v := range r.providers {
		out[k] = v
	}
	return out
}
