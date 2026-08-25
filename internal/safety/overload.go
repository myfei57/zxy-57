package safety

func (s *Service) Overload(carID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	full := s.cars.Count(carID) >= s.cars.LoadLimit(carID)
	s.overloads[carID] = full
	if full && s.auditor != nil {
		s.auditor.Record("", "overload", carID, "car at full load")
	}
	return nil
}

func (s *Service) ClearOverload(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.overloads, carID)
}
