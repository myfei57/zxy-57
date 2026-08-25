package safety

func (s *Service) Fire(buildingID string) error {
	s.mu.Lock()
	s.fires[buildingID] = true
	s.mu.Unlock()
	base := s.base(buildingID)
	for _, c := range s.cars.List(buildingID) {
		if s.auditor != nil {
			s.auditor.Record(buildingID, "fire.return", c.ID, "return car to base floor")
		}
		if err := s.cars.MoveToward(c.ID, base); err != nil {
			return err
		}
		if err := s.cars.Stop(c.ID); err != nil {
			return err
		}
	}
	if s.auditor != nil {
		s.auditor.Record(buildingID, "fire.clear", "hallcalls", "clear pending calls before return")
	}
	s.calls.ClearAll(buildingID)
	return nil
}

func (s *Service) ResetFire(buildingID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.fires, buildingID)
}
