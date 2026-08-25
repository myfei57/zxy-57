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

func TestEgHallcallAllocationFresh(t *testing.T) {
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
	hall.Attach(dispatchSvc, dispatchSvc)
	cars.AttachOrder(dispatchSvc)
	carA := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(carA.ID)
	carB := cars.New(b.ID, "car-b", "e-2", "backup", 3, 20)
	doors.New(carB.ID)
	dispatchSvc.Attach(b.ID, []string{carA.ID, carB.ID})
	first, err := hall.Register(b.ID, 1, "up", "oracle", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if first.Assigned != carA.ID {
		t.Fatalf("first call must go to the nearest car, got %s", first.Assigned)
	}
	if err := cars.MoveToward(carA.ID, 5); err != nil {
		t.Fatal(err)
	}
	if err := cars.Stop(carA.ID); err != nil {
		t.Fatal(err)
	}
	second, err := hall.Register(b.ID, 5, "down", "oracle", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if second.Assigned != carA.ID {
		t.Fatalf("allocation must read the current car position, got %s", second.Assigned)
	}
}
