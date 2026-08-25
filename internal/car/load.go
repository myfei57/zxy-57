package car

import (
	"errors"
	"fmt"
)

func (s *Service) Load(carID string, riders int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return errors.New("car not found")
	}
	if riders < 0 {
		return errors.New("negative riders")
	}
	c.Passengers += riders
	if s.auditor != nil {
		s.auditor.Record(c.BuildingID, "car.load", carID, fmt.Sprintf("%d riders", c.Passengers))
	}
	return nil
}

func (s *Service) Unload(carID string, riders int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return errors.New("car not found")
	}
	if riders < 0 {
		return errors.New("negative riders")
	}
	if riders > c.Passengers {
		riders = c.Passengers
	}
	c.Passengers -= riders
	if s.auditor != nil {
		s.auditor.Record(c.BuildingID, "car.unload", carID, fmt.Sprintf("%d riders", c.Passengers))
	}
	return nil
}
