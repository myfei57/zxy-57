package ns

type Scope struct {
	NamespaceID string
	BuildingID  string
	CarID       string
}

func (s Scope) Key() string {
	return s.NamespaceID + "/" + s.BuildingID + "/" + s.CarID
}

func (s Scope) Valid(reg *Registry) bool {
	if s.NamespaceID == "" {
		return false
	}
	_, ok := reg.Lookup(s.NamespaceID)
	return ok
}
