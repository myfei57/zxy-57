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

func TestEgCarFloorMappingFresh(t *testing.T) {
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
	if err := cars.RefreshMapping(c.ID, buildings.FloorMap(b)); err != nil {
		t.Fatal(err)
	}
	if err := buildings.AddFloor(b, 18, "18F", false); err != nil {
		t.Fatal(err)
	}
	if got := cars.Mapping(c.ID, 18); got != 17 {
		t.Fatalf("floor 18 must map to index 17 after the floor is added, got %d", got)
	}
	if got := cars.Mapping(c.ID, 17); got != 16 {
		t.Fatalf("floor 17 must map to index 16, got %d", got)
	}
}
