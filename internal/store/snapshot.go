package store

import "time"

type CarState struct {
	ID         string
	Role       string
	Floor      int
	Passengers int
}

type Snapshot struct {
	BuildingID string
	Floors     []int
	Cars       []CarState
	SavedAt    time.Time
}

func (s *Service) SaveSnapshot(snap Snapshot) error {
	data, err := Encode(snap)
	if err != nil {
		return err
	}
	return s.Persist("snapshot.json", data)
}

func (s *Service) LoadSnapshot() (Snapshot, bool) {
	data, ok := s.Load("snapshot.json")
	if !ok {
		return Snapshot{}, false
	}
	var snap Snapshot
	if err := Decode(data, &snap); err != nil {
		return Snapshot{}, false
	}
	return snap, true
}
