package elevator

import "errors"

type Config struct {
	Attributes Attributes
	MaxRiders  int
}

func DefaultConfig(attr Attributes) Config {
	return Config{Attributes: attr, MaxRiders: attr.FullCount()}
}

func (s *Service) Configure(id string, cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.elevators[id]
	if !ok {
		return errors.New("elevator not found")
	}
	item.Attributes = cfg.Attributes
	return nil
}
