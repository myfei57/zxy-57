package verifycase

import (
	"testing"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/door"
	"elevgroup/internal/ns"
	"elevgroup/internal/store"
)

func TestEgDoorReopenOrder(t *testing.T) {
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
	c := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(c.ID)
	if err := cars.MoveToward(c.ID, 4); err != nil {
		t.Fatal(err)
	}
	if err := doors.Reopen(c.ID); err == nil {
		t.Fatalf("door must not reopen while the car is moving")
	}
	if doors.IsOpen(c.ID) {
		t.Fatalf("door must stay closed while the car is moving")
	}
	if err := cars.Stop(c.ID); err != nil {
		t.Fatal(err)
	}
	if err := doors.Reopen(c.ID); err != nil {
		t.Fatalf("door must reopen after the car stops: %v", err)
	}
	if !doors.IsOpen(c.ID) {
		t.Fatalf("door must be open after the car stops")
	}
}
