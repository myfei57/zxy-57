package car

import "errors"

func (s *Service) RefreshMapping(carID string, floors []int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cars[carID]
	if !ok {
		return errors.New("car not found")
	}
	c.FloorMap = append([]int(nil), floors...)
	return nil
}

func (s *Service) Mapping(carID string, floor int) int {
	s.mu.Lock()
	c, ok := s.cars[carID]
	s.mu.Unlock()
	if !ok {
		return -1
	}
	b, ok := s.floors.Lookup(c.BuildingID)
	if !ok {
		return -1
	}
	floors := s.floors.FloorMap(b)
	for i, f := range floors {
		if f == floor {
			return i
		}
	}
	return len(floors) - 1
}
