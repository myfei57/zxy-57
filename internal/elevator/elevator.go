package elevator

import (
	"sync"
)

type Elevator struct {
	ID         string
	BuildingID string
	Name       string
	Attributes Attributes
	Mode       string
	Healthy    bool
	Available  bool
}

type Service struct {
	mu        sync.Mutex
	elevators map[string]*Elevator
}

func NewService() *Service {
	return &Service{elevators: map[string]*Elevator{}}
}

func (s *Service) Register(buildingID, id, name string, attr Attributes) *Elevator {
	s.mu.Lock()
	defer s.mu.Unlock()
	item := &Elevator{
		ID:         id,
		BuildingID: buildingID,
		Name:       name,
		Attributes: attr,
		Mode:       "normal",
		Healthy:    true,
		Available:  true,
	}
	s.elevators[id] = item
	return item
}

func (s *Service) Lookup(id string) (*Elevator, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.elevators[id]
	return item, ok
}

func (s *Service) List(buildingID string) []*Elevator {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []*Elevator{}
	for _, item := range s.elevators {
		if item.BuildingID == buildingID {
			out = append(out, item)
		}
	}
	return out
}
