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

func TestEgFireReturnOrder(t *testing.T) {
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
	for floor := 1; floor <= 12; floor++ {
		if err := buildings.AddFloor(b, floor, "", false); err != nil {
			t.Fatal(err)
		}
	}
	cars := car.NewService(nil, buildings, au, nil)
	doors := door.NewService(cars)
	cars.AttachDoors(doors)
	hall := hallcall.NewService(clock)
	safetySvc := safety.NewService(cars, hall, st, au, clock)
	carA := cars.New(b.ID, "car-a", "e-1", "main", 1, 20)
	doors.New(carA.ID)
	carB := cars.New(b.ID, "car-b", "e-2", "backup", 3, 20)
	doors.New(carB.ID)
	safetySvc.SetBaseFloor(b.ID, 1)
	if _, err := hall.Register(b.ID, 5, "up", "oracle", false, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := hall.Register(b.ID, 9, "down", "oracle", false, 0); err != nil {
		t.Fatal(err)
	}
	if err := safetySvc.Fire(b.ID); err != nil {
		t.Fatal(err)
	}
	events := au.Events(b.ID)
	clearSeq := 0
	returnSeq := 0
	for _, event := range events {
		if event.Action == "fire.clear" {
			clearSeq = event.Seq
		}
		if event.Action == "fire.return" && returnSeq == 0 {
			returnSeq = event.Seq
		}
	}
	if clearSeq == 0 || returnSeq == 0 {
		t.Fatalf("missing fire audit events")
	}
	if clearSeq >= returnSeq {
		t.Fatalf("pending calls must clear before the cars return to base")
	}
	if hall.Count(b.ID) != 0 {
		t.Fatalf("pending calls must be cleared after fire return")
	}
}
