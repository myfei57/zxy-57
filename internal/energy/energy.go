package energy

import (
	"sync"

	"elevgroup/internal/audit"
	"elevgroup/internal/store"
)

type EpochStore interface {
	SaveEpoch(epoch store.Epoch) error
	LoadEpoch(buildingID string) (store.Epoch, bool)
	NextEpoch(buildingID string) store.Epoch
}

type AuditPort interface {
	Record(scope, action, target, detail string) audit.Event
}

type Service struct {
	mu       sync.Mutex
	readings map[string]int
	cap      int
	stores   EpochStore
	auditor  AuditPort
}

func NewService(cap int, stores EpochStore, auditor AuditPort) *Service {
	return &Service{readings: map[string]int{}, cap: cap, stores: stores, auditor: auditor}
}

func (s *Service) Cap() int {
	return s.cap
}

func (s *Service) Reading(carID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readings[carID]
}
