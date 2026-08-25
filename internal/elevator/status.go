package elevator

import "errors"

type Status struct {
	Mode      string
	Healthy   bool
	Available bool
}

func (e *Elevator) Status() Status {
	return Status{Mode: e.Mode, Healthy: e.Healthy, Available: e.Available}
}

func (s *Service) StatusOf(id string) (Status, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.elevators[id]
	if !ok {
		return Status{}, false
	}
	return item.Status(), true
}

func (s *Service) MarkMode(id, mode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.elevators[id]
	if !ok {
		return errors.New("elevator not found")
	}
	item.Mode = mode
	return nil
}

func (s *Service) Availability(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.elevators[id]
	if !ok {
		return false
	}
	return item.Available
}
