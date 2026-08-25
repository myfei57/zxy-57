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
	// 先停备用梯，再停主用梯：夜间批量停梯时主用梯保持运行更久，
	// 避免主用梯先行停用后，备用梯又未接梯，导致厅召无人响应长时间空等。
	ordered := make([]*car.Car, 0, len(cars))
	ordered = append(ordered, backups...)
	ordered = append(ordered, mains...)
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
