package car

import "errors"

func (s *Service) Park(carID string) error {
	s.mu.Lock()
	c, ok := s.cars[carID]
	if !ok {
		s.mu.Unlock()
		return errors.New("car not found")
	}
	c.State = StateParked
	c.Target = c.Floor
	door := s.doors
	auditor := s.auditor
	buildingID := c.BuildingID
	role := c.Role
	s.mu.Unlock()
	if door != nil {
		door.Close(carID)
	}
	if auditor != nil {
		auditor.Record(buildingID, "car.park", carID, role)
	}
	return nil
}
