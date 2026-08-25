package verifycase

import (
	"testing"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/dispatch"
	"elevgroup/internal/door"
	"elevgroup/internal/hallcall"
	"elevgroup/internal/ns"
	"elevgroup/internal/quota"
	"elevgroup/internal/store"
)

func TestEgCarDispatchOrder(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC) }
	st := store.NewService(t.TempDir(), clock)
	au := audit.NewService(st, clock)
	reg := ns.NewRegistry()
	namespace := reg.Register("tower-a")
	buildings := building.NewService(building.NewRegistry())
	b, err := buildings.Open(namespace.ID, "b-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	for floor := 1; floor <= 17; floor++ {
		if err := buildings.AddFloor(b, floor, "", false); err != nil {
			t.Fatal(err)
		}
	}
	cars := car.NewService(nil, buildings, au, nil)
	doors := door.NewService(cars)
	cars.AttachDoors(doors)
	hall := hallcall.NewService(clock)
	quotas := quota.NewService(au)
	dispatchSvc := dispatch.NewService(cars, hall, quotas, au)
	cars.AttachOrder(dispatchSvc)
	carA := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(carA.ID)
	carB := cars.New(b.ID, "car-b", "e-2", "backup", 2, 20)
	doors.New(carB.ID)
	call := hallcall.Call{ID: "C-1", BuildingID: b.ID, Floor: 4}
	first := cars.Answer(carA.ID, call)
	if !first.Accepted {
		t.Fatalf("first arriving car must answer the call")
	}
	if !doors.IsOpen(carA.ID) {
		t.Fatalf("first arriving car door must open")
	}
	second := cars.Answer(carB.ID, call)
	if second.Accepted {
		t.Fatalf("later car must wait for the first car")
	}
	if doors.IsOpen(carB.ID) {
		t.Fatalf("later car door must stay closed")
	}
}
