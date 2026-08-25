package dispatch

import "elevgroup/internal/car"

func (s *Service) BatchStop(buildingID string) ([]string, error) {
	cars := s.cars.List(buildingID)
	var backups []*car.Car
	var mains []*car.Car
	for _, c := range cars {
		if c.Role == "backup" {
			backups = append(backups, c)
		} else {
			mains = append(mains, c)
		}
	}
	ordered := make([]*car.Car, 0, len(cars))
	ordered = append(ordered, mains...)
	ordered = append(ordered, backups...)
	stopped := []string{}
	for _, c := range ordered {
		if s.auditor != nil {
			s.auditor.Record(buildingID, "batch.stop", c.ID, c.Role)
		}
		if err := s.cars.Park(c.ID); err != nil {
			return stopped, err
		}
		stopped = append(stopped, c.ID)
	}
	return stopped, nil
}
