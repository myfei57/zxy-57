package dispatch

import (
	"sort"

	"elevgroup/internal/hallcall"
)

func (s *Service) Queue(buildingID string) []hallcall.Call {
	active := s.calls.Active(buildingID)
	out := make([]hallcall.Call, 0, len(active))
	for _, call := range active {
		out = append(out, *call)
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi := s.calls.IsPriorityActive(buildingID, out[i].Floor)
		pj := s.calls.IsPriorityActive(buildingID, out[j].Floor)
		if pi != pj {
			return pi
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Service) DeferOrdinary(call hallcall.Call) bool {
	for _, active := range s.calls.Active(call.BuildingID) {
		if active.ID == call.ID {
			continue
		}
		if s.calls.IsPriorityActive(call.BuildingID, active.Floor) {
			return true
		}
	}
	return false
}
