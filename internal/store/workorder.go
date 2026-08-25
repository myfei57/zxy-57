package store

import (
	"errors"
	"time"
)

const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

type WorkOrder struct {
	ID         string
	CarID      string
	BuildingID string
	Status     string
	Note       string
	OpenedAt   time.Time
	ClosedAt   time.Time
}

func (s *Service) LookupWorkOrder(id string) (WorkOrder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wo, ok := s.workorders[id]
	return wo, ok
}

func (s *Service) ListWorkOrders(buildingID string) []WorkOrder {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []WorkOrder{}
	for _, wo := range s.workorders {
		if wo.BuildingID == buildingID {
			out = append(out, wo)
		}
	}
	return out
}

func (s *Service) CloseWorkOrder(id string) (WorkOrder, error) {
	s.mu.Lock()
	wo, ok := s.workorders[id]
	if !ok {
		s.mu.Unlock()
		return WorkOrder{}, errors.New("work order not found")
	}
	updated := wo
	updated.Status = StatusClosed
	updated.ClosedAt = s.clock()
	s.workorders[id] = updated
	s.mu.Unlock()
	data, err := Encode(updated)
	if err != nil {
		return WorkOrder{}, err
	}
	if err := s.Persist("workorder-"+id+".json", data); err != nil {
		return WorkOrder{}, err
	}
	return wo, nil
}
