package hallcall

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Call struct {
	ID         string
	BuildingID string
	Floor      int
	Direction  string
	Priority   bool
	Source     string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	Assigned   string
	Completed  bool
}

type Allocator interface {
	Allocate(buildingID string, call Call, positions map[string]int) (string, error)
}

type PositionSource interface {
	Current(buildingID string) (map[string]int, error)
}

type Service struct {
	mu         sync.Mutex
	calls      map[string]*Call
	byBuilding map[string]map[string]*Call
	dedup      map[string]time.Time
	clock      func() time.Time
	alloc      Allocator
	positions  PositionSource
}

func NewService(clock func() time.Time) *Service {
	return &Service{
		calls:      map[string]*Call{},
		byBuilding: map[string]map[string]*Call{},
		dedup:      map[string]time.Time{},
		clock:      clock,
	}
}

func (s *Service) Attach(alloc Allocator, positions PositionSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alloc = alloc
	s.positions = positions
}

func (s *Service) Register(buildingID string, floor int, direction, source string, priority bool, window time.Duration) (*Call, error) {
	now := s.clock()
	key := s.dedupKey(buildingID, floor, direction)
	s.mu.Lock()
	if at, ok := s.dedup[key]; ok && now.Sub(at) < dedupWindow {
		s.mu.Unlock()
		return nil, errors.New("duplicate hall call within window")
	}
	call := &Call{
		ID:         uuid.NewString(),
		BuildingID: buildingID,
		Floor:      floor,
		Direction:  direction,
		Priority:   priority,
		Source:     source,
		CreatedAt:  now,
	}
	if priority && window > 0 {
		call.ExpiresAt = now.Add(window)
	}
	s.calls[call.ID] = call
	if s.byBuilding[buildingID] == nil {
		s.byBuilding[buildingID] = map[string]*Call{}
	}
	s.byBuilding[buildingID][call.ID] = call
	s.dedup[key] = now
	s.mu.Unlock()
	if err := s.allocate(call); err != nil {
		return call, err
	}
	return call, nil
}

func (s *Service) Active(buildingID string) []*Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	byID := s.byBuilding[buildingID]
	out := make([]*Call, 0, len(byID))
	for _, call := range byID {
		if !call.Completed {
			out = append(out, call)
		}
	}
	return out
}

func (s *Service) Lookup(id string) (*Call, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	call, ok := s.calls[id]
	return call, ok
}

func (s *Service) Count(buildingID string) int {
	return len(s.Active(buildingID))
}

func (s *Service) Complete(callID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	call, ok := s.calls[callID]
	if !ok {
		return errors.New("call not found")
	}
	call.Completed = true
	return nil
}
