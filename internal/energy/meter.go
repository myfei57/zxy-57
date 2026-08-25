package energy

import "fmt"

func (s *Service) Meter(carID string) int {
	return s.Reading(carID)
}

func (s *Service) Sample(carID, buildingID string, delta int) error {
	err := s.Accumulate(carID, buildingID, delta)
	if err != nil {
		return err
	}
	if s.auditor != nil {
		s.auditor.Record(buildingID, "energy.sample", carID, fmt.Sprintf("%d", delta))
	}
	return nil
}
