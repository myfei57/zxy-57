package store

import "time"

type Epoch struct {
	BuildingID string
	Number     int
	Cumulative int
	StartedAt  time.Time
}

func (s *Service) SaveEpoch(e Epoch) error {
	s.mu.Lock()
	s.epochs[e.BuildingID] = e
	s.mu.Unlock()
	data, err := Encode(e)
	if err != nil {
		return err
	}
	return s.Persist("epoch-"+e.BuildingID+".json", data)
}

func (s *Service) LoadEpoch(buildingID string) (Epoch, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.epochs[buildingID]
	return e, ok
}

func (s *Service) NextEpoch(buildingID string) Epoch {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.epochs[buildingID]
	if !ok {
		e = Epoch{BuildingID: buildingID, Number: 1, StartedAt: s.clock()}
	}
	e.Cumulative = 0
	return e
}
