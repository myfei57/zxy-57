package hallcall

func (s *Service) ClearFloor(buildingID string, floor int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, call := range s.byBuilding[buildingID] {
		if call.Floor == floor {
			delete(s.byBuilding[buildingID], id)
			delete(s.calls, id)
		}
	}
}

func (s *Service) ClearAll(buildingID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.byBuilding[buildingID] {
		delete(s.calls, id)
	}
	delete(s.byBuilding, buildingID)
}
