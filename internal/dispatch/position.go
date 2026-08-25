package dispatch

func (s *Service) Current(buildingID string) (map[string]int, error) {
	out := map[string]int{}
	for _, c := range s.cars.List(buildingID) {
		if floor, ok := s.positionCache[c.ID]; ok {
			out[c.ID] = floor
		} else {
			out[c.ID] = s.cars.Position(c.ID)
		}
	}
	return out, nil
}
