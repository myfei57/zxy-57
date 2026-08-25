package energy

type Report struct {
	BuildingID  string
	Total       int
	EpochNumber int
	Cumulative  int
	PerCar      map[string]int
}

func (s *Service) Report(buildingID string) Report {
	s.mu.Lock()
	perCar := map[string]int{}
	total := 0
	for carID, reading := range s.readings {
		perCar[carID] = reading
		total += reading
	}
	s.mu.Unlock()
	epoch, ok := s.stores.LoadEpoch(buildingID)
	number := 1
	if ok {
		number = epoch.Number
		total += epoch.Cumulative
	}
	return Report{
		BuildingID:  buildingID,
		Total:       total,
		EpochNumber: number,
		Cumulative:  epoch.Cumulative,
		PerCar:      perCar,
	}
}
