package dispatch

import (
	"sync"
	"testing"

	"elevgroup/internal/audit"
	"elevgroup/internal/car"
	"elevgroup/internal/hallcall"
)

// fakeCarPort 是仅用于测试的 CarPort 替身，记录 Park 调用顺序。
type fakeCarPort struct {
	mu       sync.Mutex
	cars     []*car.Car
	parked   []string // 按 Park 调用先后顺序记录 carID
	parkErr  error
	states   map[string]car.State
}

func (f *fakeCarPort) List(buildingID string) []*car.Car {
	out := []*car.Car{}
	for _, c := range f.cars {
		if c.BuildingID == buildingID {
			out = append(out, c)
		}
	}
	return out
}

func (f *fakeCarPort) Position(carID string) int                  { return 0 }
func (f *fakeCarPort) StateOf(carID string) car.State             { return f.states[carID] }
func (f *fakeCarPort) Count(carID string) int                     { return 0 }
func (f *fakeCarPort) IsFull(carID string) bool                   { return false }
func (f *fakeCarPort) LoadLimit(carID string) int                 { return 10 }
func (f *fakeCarPort) Answer(carID string, call hallcall.Call) car.AnswerResult {
	return car.AnswerResult{Accepted: true}
}
func (f *fakeCarPort) MoveToward(carID string, floor int) error { return nil }
func (f *fakeCarPort) Stop(carID string) error                  { return nil }
func (f *fakeCarPort) Park(carID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.parkErr != nil {
		return f.parkErr
	}
	f.parked = append(f.parked, carID)
	if f.states == nil {
		f.states = map[string]car.State{}
	}
	f.states[carID] = car.StateParked
	return nil
}
func (f *fakeCarPort) RefreshMapping(carID string, floors []int) error { return nil }
func (f *fakeCarPort) Mapping(carID string, floor int) int             { return 0 }

type fakeAuditor struct {
	events []audit.Event
}

func (f *fakeAuditor) Record(scope, action, target, detail string) audit.Event {
	e := audit.Event{Scope: scope, Action: action, Target: target, Detail: detail}
	f.events = append(f.events, e)
	return e
}

// TestBatchStopOrder_BackupBeforeMain 验证夜间批量停梯时先停备用梯、再停主用梯，
// 避免主用梯先行停用导致厅召无人响应。
func TestBatchStopOrder_BackupBeforeMain(t *testing.T) {
	cars := []*car.Car{
		{ID: "main-1", BuildingID: "B1", Role: "main", State: car.StateIdle},
		{ID: "backup-1", BuildingID: "B1", Role: "backup", State: car.StateIdle},
		{ID: "main-2", BuildingID: "B1", Role: "main", State: car.StateIdle},
		{ID: "backup-2", BuildingID: "B1", Role: "backup", State: car.StateIdle},
	}
	port := &fakeCarPort{cars: cars, states: map[string]car.State{}}
	svc := NewService(port, nil, nil, &fakeAuditor{})

	stopped, err := svc.BatchStop("B1")
	if err != nil {
		t.Fatalf("BatchStop returned error: %v", err)
	}
	if len(stopped) != len(cars) {
		t.Fatalf("expected %d stopped cars, got %d (%v)", len(cars), len(stopped), stopped)
	}

	// 备用梯必须全部排在主用梯之前被停。
	firstMain := -1
	lastBackup := -1
	for i, id := range port.parked {
		for _, c := range cars {
			if c.ID == id && c.Role == "backup" {
				lastBackup = i
			}
			if c.ID == id && c.Role == "main" && firstMain == -1 {
				firstMain = i
			}
		}
	}
	if firstMain == -1 || lastBackup == -1 {
		t.Fatalf("expected both backup and main cars, got order: %v", port.parked)
	}
	if lastBackup > firstMain {
		t.Fatalf("expected all backup cars stopped before any main car; got order: %v", port.parked)
	}

	// 返回顺序也应与停梯顺序一致。
	for i, id := range stopped {
		if id != port.parked[i] {
			t.Fatalf("returned order mismatch at %d: stopped=%v parked=%v", i, stopped, port.parked)
		}
	}
}