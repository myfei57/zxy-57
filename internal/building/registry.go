package building

import "sync"

type Registry struct {
	mu        sync.Mutex
	buildings map[string]*Building
}

func NewRegistry() *Registry {
	return &Registry{buildings: map[string]*Building{}}
}

func (r *Registry) Register(b *Building) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buildings[b.ID] = b
}
