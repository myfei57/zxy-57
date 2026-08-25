package verifycase

import (
	"testing"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/door"
	"elevgroup/internal/hallcall"
	"elevgroup/internal/ns"
	"elevgroup/internal/safety"
	"elevgroup/internal/store"
)

func TestEgMaintenanceLockoutClear(t *testing.T) {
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
	safetySvc := safety.NewService(cars, hall, st, au, clock)
	c := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(c.ID)
	if err := safetySvc.MaintenanceStart(c.ID, "WO-1"); err != nil {
		t.Fatal(err)
	}
	if !safetySvc.Locked(c.ID) {
		t.Fatalf("car must be locked while the work order is open")
	}
	if err := safetySvc.MaintenanceClose(c.ID, "WO-1"); err != nil {
		t.Fatal(err)
	}
	if safetySvc.Locked(c.ID) {
		t.Fatalf("lockout must clear when the work order closes")
	}
}
