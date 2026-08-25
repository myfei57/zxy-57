package car

import (
	"testing"

	"elevgroup/internal/hallcall"
)

// fakeOrder is a minimal OrderPort that replicates dispatch.Order semantics:
// Record assigns increasing ranks by response order (1 = first), Rank looks
// up a car's rank, and Best returns the lowest (best) rank.
type fakeOrder struct {
	ranks map[string]map[string]int
}

func newFakeOrder() *fakeOrder {
	return &fakeOrder{ranks: map[string]map[string]int{}}
}

func (o *fakeOrder) Record(carID, callID string) int {
	if o.ranks[callID] == nil {
		o.ranks[callID] = map[string]int{}
	}
	if _, ok := o.ranks[callID][carID]; !ok {
		o.ranks[callID][carID] = len(o.ranks[callID]) + 1
	}
	return o.ranks[callID][carID]
}

func (o *fakeOrder) Rank(carID, callID string) int {
	return o.ranks[callID][carID]
}

func (o *fakeOrder) Best(callID string) int {
	best := 0
	for _, rank := range o.ranks[callID] {
		if best == 0 || rank < best {
			best = rank
		}
	}
	return best
}

// fakeDoors records which cars were told to open.
type fakeDoors struct {
	opened map[string]bool
}

func (d *fakeDoors) Open(carID string) { d.opened[carID] = true }
func (d *fakeDoors) Close(carID string) {}
func (d *fakeDoors) Reopen(carID string) error { return nil }
func (d *fakeDoors) IsOpen(carID string) bool { return d.opened[carID] }

// TestAnswerFirstToArriveOpensDoors reproduces the reported fault: two cars
// answer the same hall call; the first to arrive must be the one that opens
// its doors, the later arrival must yield.
func TestAnswerFirstToArriveOpensDoors(t *testing.T) {
	order := newFakeOrder()
	doors := &fakeDoors{opened: map[string]bool{}}
	svc := NewService(doors, nil, nil, order)

	svc.New("b-1", "car-A", "e-1", "main", 5, 20)
	svc.New("b-1", "car-B", "e-2", "backup", 9, 20)

	call := hallcall.Call{ID: "call-1", BuildingID: "b-1", Floor: 7}

	// car-A answers first.
	resA := svc.Answer("car-A", call)
	if !resA.Accepted {
		t.Fatalf("first car must be accepted: %+v", resA)
	}
	if !doors.opened["car-A"] {
		t.Errorf("first car's doors must open")
	}

	// car-B answers later — must not be accepted and must not open.
	resB := svc.Answer("car-B", call)
	if resB.Accepted {
		t.Errorf("second car must not be accepted: %+v", resB)
	}
	if doors.opened["car-B"] {
		t.Errorf("second car's doors must stay closed")
	}
}

// TestAnswerSingleCar ensures a lone respondent opens its doors.
func TestAnswerSingleCar(t *testing.T) {
	order := newFakeOrder()
	doors := &fakeDoors{opened: map[string]bool{}}
	svc := NewService(doors, nil, nil, order)

	svc.New("b-1", "car-A", "e-1", "main", 5, 20)
	call := hallcall.Call{ID: "call-1", BuildingID: "b-1", Floor: 7}

	res := svc.Answer("car-A", call)
	if !res.Accepted {
		t.Fatalf("lone car must be accepted: %+v", res)
	}
	if !doors.opened["car-A"] {
		t.Errorf("lone car's doors must open")
	}
}

// TestAnswerParkedCarYields ensures a parked car never answers regardless of
// rank — it must not steal the call from an active car.
func TestAnswerParkedCarYields(t *testing.T) {
	order := newFakeOrder()
	doors := &fakeDoors{opened: map[string]bool{}}
	svc := NewService(doors, nil, nil, order)

	parked := svc.New("b-1", "car-A", "e-1", "main", 5, 20)
	parked.State = StateParked

	call := hallcall.Call{ID: "call-1", BuildingID: "b-1", Floor: 7}
	res := svc.Answer("car-A", call)
	if res.Accepted {
		t.Errorf("parked car must not be accepted")
	}
	if doors.opened["car-A"] {
		t.Errorf("parked car must not open doors")
	}
}
