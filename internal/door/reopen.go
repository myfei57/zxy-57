package door

import (
	"errors"

	"elevgroup/internal/car"
)

func (s *Service) Reopen(carID string) error {
	s.mu.Lock()
	d, ok := s.doors[carID]
	if !ok {
		s.mu.Unlock()
		return errors.New("door not found")
	}
	if s.cars.StateOf(carID) == car.StateMoving {
		d.State = StateOpen
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	return errors.New("door reopen requires a stopped car")
}
