package car

import (
	"errors"
	"fmt"
)

func (s *Service) Stop(carID string) error {
	s.mu.Lock()
	c, ok := s.cars[carID]
	if !ok {
		s.mu.Unlock()
		return errors.New("car not found")
	}
	if c.State == StateParked {
		s.mu.Unlock()
		return errors.New("parked car cannot stop")
	}
	c.Floor = c.Target
	c.State = StateStopped
	door := s.doors
	auditor := s.auditor
	buildingID := c.BuildingID
	floor := c.Floor
	s.mu.Unlock()
	if door != nil {
		door.Close(carID)
	}
	if auditor != nil {
		auditor.Record(buildingID, "car.stop", carID, fmt.Sprintf("floor %d", floor))
	}
	return nil
}
