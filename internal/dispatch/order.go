package dispatch

type Order struct {
	ranks map[string]map[string]int
}

func NewOrder() *Order {
	return &Order{ranks: map[string]map[string]int{}}
}

func (o *Order) Record(carID, callID string) int {
	if o.ranks[callID] == nil {
		o.ranks[callID] = map[string]int{}
	}
	if _, ok := o.ranks[callID][carID]; !ok {
		o.ranks[callID][carID] = len(o.ranks[callID]) + 1
	}
	return o.ranks[callID][carID]
}

func (o *Order) Rank(carID, callID string) int {
	return o.ranks[callID][carID]
}

// Best returns the best (lowest) rank for a call. The lower the rank, the
// earlier the car responded, so the lowest rank corresponds to the first car
// to arrive — the one that should be allowed to open its doors.
func (o *Order) Best(callID string) int {
	best := 0
	for _, rank := range o.ranks[callID] {
		if best == 0 || rank < best {
			best = rank
		}
	}
	return best
}

func (o *Order) Reset(callID string) {
	delete(o.ranks, callID)
}
