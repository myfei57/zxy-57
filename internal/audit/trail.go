package audit

func (s *Service) Trail(scope string) []Event {
	return s.Events(scope)
}

func (s *Service) Snapshot() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.events...)
}

func (s *Service) Count(scope string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, event := range s.events {
		if event.Scope == scope {
			total++
		}
	}
	return total
}
