package quota

import "fmt"

func (s *Service) TryConsume(carID, buildingID string, runs int) bool {
	if runs <= 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, ok := s.policies[buildingID]
	if !ok {
		policy = DefaultPolicy()
	}
	if s.ledgers[buildingID] == nil {
		s.ledgers[buildingID] = map[string]*Ledger{}
	}
	ledger := s.ledgers[buildingID][carID]
	if ledger == nil {
		ledger = &Ledger{CarID: carID}
		s.ledgers[buildingID][carID] = ledger
	}
	if ledger.Runs+runs > policy.DailyRuns {
		return false
	}
	ledger.Runs += runs
	ledger.Reserved += runs
	if s.auditor != nil {
		s.auditor.Record(buildingID, "quota.consume", carID, fmt.Sprintf("%d", runs))
	}
	return true
}
