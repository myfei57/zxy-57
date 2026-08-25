package dispatch

import "testing"

// TestOrderFirstToArriveWins locks in the first-to-arrive-opens-doors
// invariant: Record() assigns the lowest rank to the car that responds first,
// so Best() must return that lowest rank. The car whose rank equals Best() is
// the one that arrived first and is the one that should be accepted.
func TestOrderFirstToArriveWins(t *testing.T) {
	o := NewOrder()
	callID := "call-1"

	// car-A answers first, then car-B.
	rankA := o.Record("car-A", callID)
	rankB := o.Record("car-B", callID)

	if rankA != 1 || rankB != 2 {
		t.Fatalf("ranks: got A=%d B=%d, want A=1 B=2", rankA, rankB)
	}

	best := o.Best(callID)
	if best != 1 {
		t.Fatalf("Best: got %d, want 1 (first to arrive)", best)
	}

	// Only the first car (rank == Best, i.e. rank <= Best) should be accepted.
	acceptedA := rankA <= best
	acceptedB := rankB <= best
	if !acceptedA {
		t.Errorf("first car should be accepted: rankA=%d best=%d", rankA, best)
	}
	if acceptedB {
		t.Errorf("second car must not be accepted: rankB=%d best=%d", rankB, best)
	}
}

// TestOrderSingleCar ensures a lone respondent is accepted.
func TestOrderSingleCar(t *testing.T) {
	o := NewOrder()
	callID := "call-2"
	rank := o.Record("car-A", callID)
	best := o.Best(callID)
	if rank != 1 || best != 1 {
		t.Fatalf("got rank=%d best=%d, want 1/1", rank, best)
	}
	if !(rank <= best) {
		t.Errorf("lone car must be accepted: rank=%d best=%d", rank, best)
	}
}

// TestOrderEmpty ensures Best returns 0 when no car has responded, so the
// `rank <= Best` check (with rank >= 1) rejects everyone — safe default.
func TestOrderEmpty(t *testing.T) {
	o := NewOrder()
	if best := o.Best("call-3"); best != 0 {
		t.Fatalf("empty Best: got %d, want 0", best)
	}
}
