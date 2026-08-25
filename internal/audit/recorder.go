package audit

func (s *Service) Events(scope string) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Event{}
	for _, event := range s.events {
		if event.Scope == scope {
			out = append(out, event)
		}
	}
	return out
}

func (s *Service) Last(scope string) (Event, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.events) - 1; i >= 0; i-- {
		if s.events[i].Scope == scope {
			return s.events[i], true
		}
	}
	return Event{}, false
}
