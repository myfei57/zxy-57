package hallcall

func (s *Service) IsPriorityActive(buildingID string, floor int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, call := range s.byBuilding[buildingID] {
		if call.Floor == floor && call.Priority && s.clock().Before(call.ExpiresAt) {
			return true
		}
	}
	return false
}
