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

func TestEgBatchStopOrder(t *testing.T) {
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
	carA := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(carA.ID)
	carB := cars.New(b.ID, "car-b", "e-2", "backup", 3, 20)
	doors.New(carB.ID)
	dispatchSvc.Attach(b.ID, []string{carA.ID, carB.ID})
	stopped, err := dispatchSvc.BatchStop(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stopped) != 2 {
		t.Fatalf("expected two stopped cars, got %d", len(stopped))
	}
	events := au.Events(b.ID)
	backupSeq := 0
	mainSeq := 0
	for _, event := range events {
		if event.Action == "batch.stop" && event.Target == carB.ID {
			backupSeq = event.Seq
		}
		if event.Action == "batch.stop" && event.Target == carA.ID {
			mainSeq = event.Seq
		}
	}
	if backupSeq == 0 || mainSeq == 0 {
		t.Fatalf("missing batch stop audit events")
	}
	if backupSeq >= mainSeq {
		t.Fatalf("backup car must stop before the main car")
	}
}
