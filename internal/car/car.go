package car

import (
	"sync"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
)

type State string

const (
	StateIdle    State = "idle"
	StateMoving  State = "moving"
	StateStopped State = "stopped"
	StateParked  State = "parked"
)

type AnswerResult struct {
	Accepted bool
	Rank     int
}

type DoorPort interface {
	Open(carID string)
	Close(carID string)
	Reopen(carID string) error
	IsOpen(carID string) bool
}

type OrderPort interface {
	Record(carID, callID string) int
	Rank(carID, callID string) int
	Best(callID string) int
}

type AuditPort interface {
	Record(scope, action, target, detail string) audit.Event
}

type Car struct {
	ID         string
	BuildingID string
	ElevatorID string
	Role       string
	Floor      int
	Target     int
	Passengers int
	LoadLimit  int
	State      State
	FloorMap   []int
}

type Service struct {
	mu      sync.Mutex
	cars    map[string]*Car
	doors   DoorPort
	floors  *building.Service
	auditor AuditPort
	order   OrderPort
}

func NewService(doors DoorPort, floors *building.Service, auditor AuditPort, order OrderPort) *Service {
	return &Service{cars: map[string]*Car{}, doors: doors, floors: floors, auditor: auditor, order: order}
}

func (s *Service) AttachDoors(d DoorPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.doors = d
}

func (s *Service) AttachOrder(o OrderPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.order = o
}

func (s *Service) New(buildingID, id, elevatorID, role string, floor, loadLimit int) *Car {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := &Car{
		ID:         id,
		BuildingID: buildingID,
		ElevatorID: elevatorID,
		Role:       role,
		Floor:      floor,
		Target:     floor,
		LoadLimit:  loadLimit,
		State:      StateIdle,
	}
	s.cars[id] = c
	return c
}

func (s *Service) List(buildingID string) []*Car {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []*Car{}
	for _, c := range s.cars {
		if c.BuildingID == buildingID {
			out = append(out, c)
		}
	}
	return out
}

func (s *Service) Position(carID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return 0
	}
	return c.Floor
}

func (s *Service) StateOf(carID string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return StateParked
	}
	return c.State
}

func (s *Service) Count(carID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return 0
	}
	return c.Passengers
}

func (s *Service) IsFull(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return false
	}
	return c.Passengers >= c.LoadLimit
}

func (s *Service) LoadLimit(carID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return 0
	}
	return c.LoadLimit
}
