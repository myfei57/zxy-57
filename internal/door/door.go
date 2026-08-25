package door

import (
	"sync"

	"elevgroup/internal/car"
)

type State string

const (
	StateClosed  State = "closed"
	StateOpen    State = "open"
	StateBlocked State = "blocked"
)

type CarPort interface {
	StateOf(carID string) car.State
	Position(carID string) int
}

type Door struct {
	CarID      string
	State      State
	Obstructed bool
}

type Service struct {
	mu    sync.Mutex
	doors map[string]*Door
	cars  CarPort
}

func NewService(cars CarPort) *Service {
	return &Service{doors: map[string]*Door{}, cars: cars}
}

func (s *Service) New(carID string) *Door {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := &Door{CarID: carID, State: StateClosed}
	s.doors[carID] = d
	return d
}

func (s *Service) Open(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.doors[carID]; ok && !d.Obstructed {
		d.State = StateOpen
	}
}

func (s *Service) Close(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.doors[carID]; ok {
		d.State = StateClosed
	}
}
