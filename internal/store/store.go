package store

import (
	"errors"
	"os"
	"sync"
	"time"
)

type Service struct {
	dir        string
	mu         sync.Mutex
	files      map[string][]byte
	workorders map[string]WorkOrder
	epochs     map[string]Epoch
	clock      func() time.Time
}

func NewService(dir string, clock func() time.Time) *Service {
	s := &Service{
		dir:        dir,
		files:      map[string][]byte{},
		workorders: map[string]WorkOrder{},
		epochs:     map[string]Epoch{},
		clock:      clock,
	}
	_ = os.MkdirAll(dir, 0o755)
	s.loadFiles()
	return s
}

func (s *Service) SaveWorkOrder(wo WorkOrder) error {
	if wo.ID == "" {
		return errors.New("work order id is required")
	}
	s.mu.Lock()
	s.workorders[wo.ID] = wo
	s.mu.Unlock()
	data, err := Encode(wo)
	if err != nil {
		return err
	}
	return s.Persist("workorder-"+wo.ID+".json", data)
}
