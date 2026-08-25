package dispatch

import (
	"errors"
	"sync"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/hallcall"
)

type CarPort interface {
	List(buildingID string) []*car.Car
	Position(carID string) int
	StateOf(carID string) car.State
	Count(carID string) int
	IsFull(carID string) bool
	LoadLimit(carID string) int
	Answer(carID string, call hallcall.Call) car.AnswerResult
	MoveToward(carID string, floor int) error
	Stop(carID string) error
	Park(carID string) error
	RefreshMapping(carID string, floors []int) error
	Mapping(carID string, floor int) int
}

type CallPort interface {
	Active(buildingID string) []*hallcall.Call
	Lookup(id string) (*hallcall.Call, bool)
	IsPriorityActive(buildingID string, floor int) bool
	ClearAll(buildingID string)
	Complete(callID string) error
}

type QuotaPort interface {
	TryConsume(carID, buildingID string, runs int) bool
}

type AuditPort interface {
	Record(scope, action, target, detail string) audit.Event
}

type Service struct {
	mu            sync.Mutex
	groups        map[string][]string
	cars          CarPort
	calls         CallPort
	quotas        QuotaPort
	auditor       AuditPort
	strategy      Strategy
	order         *Order
	positionCache map[string]int
	loadCache     map[string]int
}

func NewService(cars CarPort, calls CallPort, quotas QuotaPort, auditor AuditPort) *Service {
	return &Service{
		groups:        map[string][]string{},
		cars:          cars,
		calls:         calls,
		quotas:        quotas,
		auditor:       auditor,
		strategy:      DefaultStrategy(),
		order:         NewOrder(),
		positionCache: map[string]int{},
		loadCache:     map[string]int{},
	}
}

func (s *Service) Attach(buildingID string, carIDs []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[buildingID] = append([]string(nil), carIDs...)
}

func (s *Service) Allocate(buildingID string, call hallcall.Call, positions map[string]int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cars := s.cars.List(buildingID)
	if len(cars) == 0 {
		return "", errors.New("no cars in building")
	}
	bestID := ""
	bestDist := -1
	for _, c := range cars {
		if c.State == car.StateParked {
			continue
		}
		dist := building.Distance(positions[c.ID], call.Floor)
		tieBetter := c.State == car.StateIdle
		if !tieBetter && c.State == car.StateMoving && building.Between(call.Floor, c.Floor, c.Target) {
			tieBetter = true
		}
		if bestDist == -1 || dist < bestDist || (dist == bestDist && tieBetter) {
			bestID, bestDist = c.ID, dist
		}
	}
	if bestID == "" {
		return "", errors.New("no available car")
	}
	if s.quotas != nil && !s.quotas.TryConsume(bestID, buildingID, 1) {
		return "", errors.New("quota exhausted")
	}
	s.positionCache[bestID] = positions[bestID]
	s.loadCache[bestID] = s.cars.Count(bestID)
	return bestID, nil
}

func (s *Service) AnswerCall(carID, callID string) (car.AnswerResult, error) {
	call, ok := s.calls.Lookup(callID)
	if !ok {
		return car.AnswerResult{}, errors.New("call not found")
	}
	result := s.cars.Answer(carID, *call)
	s.mu.Lock()
	s.positionCache[carID] = s.cars.Position(carID)
	s.loadCache[carID] = s.cars.Count(carID)
	s.mu.Unlock()
	return result, nil
}

func (s *Service) Rank(carID, callID string) int {
	return s.order.Rank(carID, callID)
}

func (s *Service) Record(carID, callID string) int {
	return s.order.Record(carID, callID)
}

func (s *Service) Best(callID string) int {
	return s.order.Best(callID)
}

func (s *Service) ResetOrder(callID string) {
	s.order.Reset(callID)
}
