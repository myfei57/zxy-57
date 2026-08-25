package safety

func (s *Service) Fire(buildingID string) error {
	s.mu.Lock()
	s.fires[buildingID] = true
	s.mu.Unlock()
	base := s.base(buildingID)
	// Clear pending hall calls before returning cars to base. Otherwise a car
	// arrives at the base floor and opens its doors while the dispatch layer is
	// still answering queued calls, which re-triggers the doors and leaves the
	// fire panel latched.
	if s.auditor != nil {
		s.auditor.Record(buildingID, "fire.clear", "hallcalls", "clear pending calls before return")
	}
	s.calls.ClearAll(buildingID)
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
	return nil
}

func (s *Service) ResetFire(buildingID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.fires, buildingID)
}
