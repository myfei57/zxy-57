package dispatch

// Current returns each car's live floor so allocation never acts on a stale
// position. Reading the car service directly (not a snapshot) is what keeps
// dispatch consistent with cars that moved since the last call was answered.
func (s *Service) Current(buildingID string) (map[string]int, error) {
	out := map[string]int{}
	for _, c := range s.cars.List(buildingID) {
		out[c.ID] = s.cars.Position(c.ID)
	}
	return out, nil
}
