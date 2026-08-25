package car

type Cabin struct {
	ID         string
	BuildingID string
	ElevatorID string
	Role       string
	Floor      int
	Target     int
	Passengers int
	LoadLimit  int
	State      State
	DoorOpen   bool
	Full       bool
}

func (s *Service) Cabin(carID string) Cabin {
	s.mu.Lock()
	c, ok := s.cars[carID]
	if !ok {
		s.mu.Unlock()
		return Cabin{}
	}
	out := Cabin{
		ID:         c.ID,
		BuildingID: c.BuildingID,
		ElevatorID: c.ElevatorID,
		Role:       c.Role,
		Floor:      c.Floor,
		Target:     c.Target,
		Passengers: c.Passengers,
		LoadLimit:  c.LoadLimit,
		State:      c.State,
		Full:       c.Passengers >= c.LoadLimit,
	}
	s.mu.Unlock()
	if s.doors != nil {
		out.DoorOpen = s.doors.IsOpen(carID)
	}
	return out
}
