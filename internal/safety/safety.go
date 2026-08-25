package safety

import (
	"sync"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/car"
	"elevgroup/internal/hallcall"
	"elevgroup/internal/store"
)

type CarPort interface {
	List(buildingID string) []*car.Car
	MoveToward(carID string, floor int) error
	Stop(carID string) error
	Park(carID string) error
	StateOf(carID string) car.State
	Position(carID string) int
	Count(carID string) int
	LoadLimit(carID string) int
}

type CallPort interface {
	Active(buildingID string) []*hallcall.Call
	ClearAll(buildingID string)
}

type WorkOrderPort interface {
	SaveWorkOrder(wo store.WorkOrder) error
	CloseWorkOrder(id string) (store.WorkOrder, error)
	LookupWorkOrder(id string) (store.WorkOrder, bool)
}

type AuditPort interface {
	Record(scope, action, target, detail string) audit.Event
}

type Service struct {
	mu          sync.Mutex
	fires       map[string]bool
	lockouts    map[string]bool
	inspections map[string]bool
	overloads   map[string]bool
	cars        CarPort
	calls       CallPort
	stores      WorkOrderPort
	auditor     AuditPort
	clock       func() time.Time
	bases       map[string]int
}

func NewService(cars CarPort, calls CallPort, stores WorkOrderPort, auditor AuditPort, clock func() time.Time) *Service {
	return &Service{
		fires:       map[string]bool{},
		lockouts:    map[string]bool{},
		inspections: map[string]bool{},
		overloads:   map[string]bool{},
		cars:        cars,
		calls:       calls,
		stores:      stores,
		auditor:     auditor,
		clock:       clock,
		bases:       map[string]int{},
	}
}

func (s *Service) SetBaseFloor(buildingID string, base int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bases[buildingID] = base
}

func (s *Service) FireState(buildingID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fires[buildingID]
}

func (s *Service) base(buildingID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bases[buildingID]
}

func (s *Service) Locked(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lockouts[carID]
}

func (s *Service) Overloaded(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overloads[carID]
}

func (s *Service) Inspection(carID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inspections[carID]
}
