package hallcall

func (s *Service) allocate(call *Call) error {
	s.mu.Lock()
	alloc := s.alloc
	positions := s.positions
	s.mu.Unlock()
	if alloc == nil || positions == nil {
		return nil
	}
	current, err := positions.Current(call.BuildingID)
	if err != nil {
		return err
	}
	carID, err := alloc.Allocate(call.BuildingID, *call, current)
	if err != nil {
		return err
	}
	s.mu.Lock()
	call.Assigned = carID
	s.mu.Unlock()
	return nil
}
