package dispatch

type Strategy struct {
	Name          string
	MaxWait       int
	FullThreshold int
}

func DefaultStrategy() Strategy {
	return Strategy{Name: "balanced", MaxWait: 90, FullThreshold: 0}
}

func (s *Service) Strategy() Strategy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.strategy
}

func (s *Service) SetStrategy(st Strategy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.strategy = st
}
