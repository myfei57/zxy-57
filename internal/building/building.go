package building

import (
	"errors"
	"sync"
)

type Building struct {
	ID          string
	NamespaceID string
	BaseFloor   int
	Floors      map[int]*Floor
	Order       []int
}

type Service struct {
	mu   sync.Mutex
	reg  *Registry
	byID map[string]*Building
	byNS map[string][]string
}

func NewService(reg *Registry) *Service {
	return &Service{reg: reg, byID: map[string]*Building{}, byNS: map[string][]string{}}
}

func (s *Service) Open(namespaceID, id string, base int) (*Building, error) {
	if namespaceID == "" || id == "" {
		return nil, errors.New("namespace and id are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byID[id]; exists {
		return nil, errors.New("building already exists")
	}
	b := &Building{
		ID:          id,
		NamespaceID: namespaceID,
		BaseFloor:   base,
		Floors:      map[int]*Floor{},
	}
	s.byID[id] = b
	s.byNS[namespaceID] = append(s.byNS[namespaceID], id)
	s.reg.Register(b)
	return b, nil
}

func (s *Service) Lookup(id string) (*Building, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.byID[id]
	return b, ok
}

func (s *Service) List(namespaceID string) []*Building {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := s.byNS[namespaceID]
	out := make([]*Building, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.byID[id])
	}
	return out
}

func (s *Service) Base(b *Building) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return b.BaseFloor
}
