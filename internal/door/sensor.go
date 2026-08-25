package door

func (s *Service) Obstruct(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.doors[carID]; ok {
		d.Obstructed = true
		d.State = StateBlocked
	}
}

func (s *Service) ClearObstruction(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d, ok := s.doors[carID]; ok {
		d.Obstructed = false
		d.State = StateClosed
	}
}

func (s *Service) Blocked(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.doors[carID]
	if !ok {
		return false
	}
	return d.Obstructed
}
