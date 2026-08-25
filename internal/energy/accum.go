package energy

import "errors"

func (s *Service) Accumulate(carID, buildingID string, delta int) error {
	if delta <= 0 {
		return errors.New("delta must be positive")
	}
	s.mu.Lock()
	cur := s.readings[carID]
	next := cur + delta
	if next > s.cap {
		overflow := next - s.cap
		epoch := s.stores.NextEpoch(buildingID)
		epoch.Cumulative = cur + overflow
		s.readings[carID] = overflow
		s.mu.Unlock()
		return s.stores.SaveEpoch(epoch)
	}
	s.readings[carID] = next
	s.mu.Unlock()
	return nil
}
