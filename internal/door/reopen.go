package door

import (
	"errors"

	"elevgroup/internal/car"
)

func (s *Service) Reopen(carID string) error {
	s.mu.Lock()
	d, ok := s.doors[carID]
	if !ok {
		s.mu.Unlock()
		return errors.New("door not found")
	}
	if s.cars.StateOf(carID) == car.StateMoving {
		// 门区重开必须先停稳轿厢，严禁在移动中开门，
		// 否则轿厢急停会触发报警并有摔倒风险。
		s.mu.Unlock()
		return errors.New("door reopen requires a stopped car")
	}
	d.State = StateOpen
	s.mu.Unlock()
	return nil
}
