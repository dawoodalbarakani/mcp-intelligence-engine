package capability

import (
	"sort"
	"strings"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	items map[string]Capability
}

func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Capability)}
}

func (r *Registry) Register(item Capability) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := item.Key()
	if _, exists := r.items[key]; exists {
		return ErrDuplicateCapabilityVersion
	}
	r.items[key] = item
	return nil
}

func (r *Registry) List() []Capability {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]Capability, 0, len(r.items))
	for _, item := range r.items {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Key() < items[j].Key() })
	return items
}

func (r *Registry) Search(query string) []Capability {
	query = strings.ToLower(strings.TrimSpace(query))
	items := r.List()
	if query == "" {
		return items
	}

	matches := make([]Capability, 0)
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Name()), query) ||
			strings.Contains(strings.ToLower(item.Description()), query) {
			matches = append(matches, item)
		}
	}
	return matches
}

func (r *Registry) Inspect(name, version string) (Capability, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.items[name+"@"+version]
	return item, ok
}
