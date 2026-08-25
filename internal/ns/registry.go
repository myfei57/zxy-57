package ns

import (
	"sync"

	"github.com/google/uuid"
)

type Registry struct {
	mu         sync.Mutex
	namespaces map[string]*Namespace
	order      []string
}

func NewRegistry() *Registry {
	return &Registry{namespaces: map[string]*Namespace{}}
}

func (r *Registry) Register(name string) *Namespace {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.namespaces {
		if existing.Name == name {
			return existing
		}
	}
	item := &Namespace{ID: uuid.NewString(), Name: name}
	r.namespaces[item.ID] = item
	r.order = append(r.order, item.ID)
	return item
}

func (r *Registry) Lookup(id string) (*Namespace, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.namespaces[id]
	return item, ok
}

func (r *Registry) List() []*Namespace {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*Namespace, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.namespaces[id])
	}
	return out
}
