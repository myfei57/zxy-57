package safety

import "errors"

func (s *Service) EnterInspection(carID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lockouts[carID] {
		return errors.New("car is locked for maintenance")
	}
	s.inspections[carID] = true
	return nil
}

func (s *Service) ExitInspection(carID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.inspections, carID)
	return nil
}
