package dispatch

func (s *Service) BypassVerdict(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadCache[carID] >= s.cars.LoadLimit(carID)
}
