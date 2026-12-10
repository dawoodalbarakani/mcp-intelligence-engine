package capability

import "sync"

type Registry struct {
	mu sync.RWMutex
	items map[string]Capability
}

func NewRegistry() *Registry { return &Registry{items: make(map[string]Capability)} }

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
	for _, item := range r.items { items = append(items, item) }
	return items
}
