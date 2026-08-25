package dispatch

func (s *Service) Current(buildingID string) (map[string]int, error) {
	out := map[string]int{}
	for _, c := range s.cars.List(buildingID) {
		out[c.ID] = s.cars.Position(c.ID)
	}
	return out, nil
}
