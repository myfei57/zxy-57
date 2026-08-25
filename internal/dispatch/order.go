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

func (o *Order) Best(callID string) int {
	best := 0
	for _, rank := range o.ranks[callID] {
		if rank > best {
			best = rank
		}
	}
	return best
}

func (o *Order) Reset(callID string) {
	delete(o.ranks, callID)
}
