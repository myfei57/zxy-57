package safety

func (s *Service) ApplyLockout(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockouts[carID] = true
}

func (s *Service) ReleaseLockout(carID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.lockouts, carID)
}
