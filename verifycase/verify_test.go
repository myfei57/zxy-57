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

func TestEgFullcarLoadCountFresh(t *testing.T) {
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
	c := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(c.ID)
	dispatchSvc.Attach(b.ID, []string{c.ID})
	if err := cars.Load(c.ID, 20); err != nil {
		t.Fatal(err)
	}
	if !dispatchSvc.BypassVerdict(c.ID) {
		t.Fatalf("a full car must bypass the remaining stops")
	}
}
