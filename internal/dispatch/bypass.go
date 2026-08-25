package dispatch

// BypassVerdict reports whether a car is full and should run express,
// skipping intermediate stops. It reads the live passenger count straight
// from the car service so the verdict reflects the latest load/unload — the
// cached count populated during Allocate/AnswerCall is stale as soon as
// riders board or alight, which previously made full cars keep stopping.
func (s *Service) BypassVerdict(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cars.IsFull(carID)
}
