package elevator

type Attributes struct {
	Capacity       int
	Speed          int
	LoadFactor     int
	EnergyPerFloor int
}

func NewAttributes(capacity, speed, loadFactor, energyPerFloor int) Attributes {
	return Attributes{Capacity: capacity, Speed: speed, LoadFactor: loadFactor, EnergyPerFloor: energyPerFloor}
}

func (a Attributes) FullCount() int {
	if a.LoadFactor <= 0 {
		return a.Capacity
	}
	return a.Capacity * a.LoadFactor / 100
}

func (a Attributes) EnergyStep() int {
	if a.EnergyPerFloor <= 0 {
		return 1
	}
	return a.EnergyPerFloor
}
