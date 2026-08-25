package car

import (
	"errors"
	"fmt"

	"elevgroup/internal/building"
)

func (s *Service) MoveToward(carID string, floor int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return errors.New("car not found")
	}
	if c.State == StateParked {
		return errors.New("parked car cannot move")
	}
	c.Target = floor
	c.State = StateMoving
	if s.auditor != nil {
		direction := building.Direction(c.Floor, floor)
		s.auditor.Record(c.BuildingID, "car.move", carID, fmt.Sprintf("target %d %s", floor, direction))
	}
	return nil
}
