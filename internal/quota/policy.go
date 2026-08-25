package quota

import "errors"

func DefaultPolicy() Policy {
	return Policy{DailyRuns: 10000, BackupReserve: 2, PeakWindowStart: 7, PeakWindowEnd: 9}
}

func (s *Service) ApplyPolicy(buildingID string, p Policy) error {
	if p.DailyRuns <= 0 {
		return errors.New("daily runs must be positive")
	}
	if p.BackupReserve < 0 {
		return errors.New("backup reserve cannot be negative")
	}
	s.mu.Lock()
	s.policies[buildingID] = p
	s.mu.Unlock()
	return nil
}
