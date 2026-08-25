package building

import (
	"errors"
	"sort"
)

type Floor struct {
	Number  int
	Label   string
	Service bool
}

func (s *Service) AddFloor(b *Building, number int, label string, service bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if number <= 0 {
		return errors.New("floor number must be positive")
	}
	if _, exists := b.Floors[number]; exists {
		return errors.New("floor already exists")
	}
	b.Floors[number] = &Floor{Number: number, Label: label, Service: service}
	b.Order = append(b.Order, number)
	sort.Ints(b.Order)
	return nil
}

func (s *Service) FloorMap(b *Building) []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int, len(b.Order))
	copy(out, b.Order)
	return out
}

func (s *Service) Validate(b *Building, floor int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := b.Floors[floor]
	return ok
}
