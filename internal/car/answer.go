package car

import "elevgroup/internal/hallcall"

func (s *Service) Answer(carID string, call hallcall.Call) AnswerResult {
	s.mu.Lock()
	c, ok := s.cars[carID]
	if !ok {
		s.mu.Unlock()
		return AnswerResult{}
	}
	if c.State == StateParked {
		s.mu.Unlock()
		return AnswerResult{}
	}
	order := s.order
	s.mu.Unlock()
	if order == nil {
		return AnswerResult{}
	}
	rank := order.Record(carID, call.ID)
	// Best() is the lowest rank, i.e. the first car to respond. Only that car
	// — the first to arrive — should open its doors; later arrivals must yield.
	accepted := rank <= order.Best(call.ID)
	if accepted && s.doors != nil {
		s.doors.Open(carID)
	}
	return AnswerResult{Accepted: accepted, Rank: rank}
}
