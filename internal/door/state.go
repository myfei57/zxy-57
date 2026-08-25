package door

func (s *Service) StateOf(carID string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.doors[carID]
	if !ok {
		return StateClosed
	}
	return d.State
}

func (s *Service) IsOpen(carID string) bool {
	return s.StateOf(carID) == StateOpen
}
