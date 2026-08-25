package console

type CarView struct {
	ID         string
	BuildingID string
	ElevatorID string
	Role       string
	Floor      int
	Target     int
	Passengers int
	LoadLimit  int
	State      string
	DoorOpen   bool
	Blocked    bool
	Full       bool
	Locked     bool
	Inspection bool
	Overloaded bool
}

type CallView struct {
	ID        string
	Building  string
	Floor     int
	Direction string
	Priority  bool
	Source    string
	Assigned  string
	CreatedAt string
	ExpiresAt string
}

type QueueView struct {
	Building string
	Calls    []CallView
	Strategy string
}

type AlarmView struct {
	Fire       bool
	Calls      int
	Locked     []string
	Inspection []string
	Overloaded []string
	WorkOrders int
	EnergyUsed int
}

type BuildingView struct {
	ID          string
	NamespaceID string
	BaseFloor   int
	Floors      int
}
