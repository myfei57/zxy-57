package dispatch

func (s *Service) BypassVerdict(carID string) bool {
	return s.cars.IsFull(carID)
}
