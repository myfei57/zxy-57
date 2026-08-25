package quota

import (
	"sync"

	"elevgroup/internal/audit"
)

type AuditPort interface {
	Record(scope, action, target, detail string) audit.Event
}

type Policy struct {
	DailyRuns       int
	BackupReserve   int
	PeakWindowStart int
	PeakWindowEnd   int
}

type Ledger struct {
	CarID    string
	Runs     int
	Reserved int
}

type Service struct {
	mu       sync.Mutex
	policies map[string]Policy
	ledgers  map[string]map[string]*Ledger
	auditor  AuditPort
}

func NewService(auditor AuditPort) *Service {
	return &Service{policies: map[string]Policy{}, ledgers: map[string]map[string]*Ledger{}, auditor: auditor}
}

func (s *Service) Policy(buildingID string) Policy {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.policies[buildingID]
	if !ok {
		return DefaultPolicy()
	}
	return p
}
