package verifycase

import (
	"testing"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/energy"
	"elevgroup/internal/ns"
	"elevgroup/internal/store"
)

func TestEgEnergyEpochRollover(t *testing.T) {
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
	energySvc := energy.NewService(100, st, au)
	if err := energySvc.Sample("car-a", b.ID, 95); err != nil {
		t.Fatal(err)
	}
	if err := energySvc.Sample("car-a", b.ID, 10); err != nil {
		t.Fatal(err)
	}
	if got := energySvc.Reading("car-a"); got != 5 {
		t.Fatalf("reading after rollover must be the overflow remainder, got %d", got)
	}
	report := energySvc.Report(b.ID)
	if report.EpochNumber != 2 {
		t.Fatalf("epoch must advance on rollover, got %d", report.EpochNumber)
	}
	if report.Total <= 0 {
		t.Fatalf("total usage must stay positive after rollover, got %d", report.Total)
	}
}
