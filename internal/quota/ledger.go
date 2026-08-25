package quota

func (s *Service) Ledger(buildingID string) []Ledger {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Ledger{}
	for _, ledger := range s.ledgers[buildingID] {
		out = append(out, *ledger)
	}
	return out
}

func (s *Service) Remaining(carID, buildingID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, ok := s.policies[buildingID]
	if !ok {
		policy = DefaultPolicy()
	}
	ledger := s.ledgers[buildingID][carID]
	if ledger == nil {
		return policy.DailyRuns
	}
	remaining := policy.DailyRuns - ledger.Runs
	if remaining < 0 {
		return 0
	}
	return remaining
}
