package hallcall

import "time"

type Window struct {
	Floor int
	Until time.Time
}

func (s *Service) Windows(buildingID string) []Window {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Window{}
	for _, call := range s.byBuilding[buildingID] {
		if call.Priority && s.clock().Before(call.ExpiresAt) {
			out = append(out, Window{Floor: call.Floor, Until: call.ExpiresAt})
		}
	}
	return out
}
