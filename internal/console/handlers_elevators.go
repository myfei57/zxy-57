package console

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/elevator"
)

func (s *Server) firstBuilding() (*building.Building, bool) {
	for _, namespace := range s.app.NS.List() {
		list := s.app.Buildings.List(namespace.ID)
		if len(list) > 0 {
			return list[0], true
		}
	}
	return nil, false
}

func (s *Server) cabins(buildingID string) []car.Cabin {
	cars := s.app.Cars.List(buildingID)
	out := make([]car.Cabin, 0, len(cars))
	for _, c := range cars {
		out = append(out, s.app.Cars.Cabin(c.ID))
	}
	return out
}

func (s *Server) carView(cab car.Cabin) CarView {
	return CarView{
		ID:         cab.ID,
		BuildingID: cab.BuildingID,
		ElevatorID: cab.ElevatorID,
		Role:       cab.Role,
		Floor:      cab.Floor,
		Target:     cab.Target,
		Passengers: cab.Passengers,
		LoadLimit:  cab.LoadLimit,
		State:      string(cab.State),
		DoorOpen:   cab.DoorOpen,
		Blocked:    s.app.Doors.Blocked(cab.ID),
		Full:       cab.Full,
		Locked:     s.app.Safety.Locked(cab.ID),
		Inspection: s.app.Safety.Inspection(cab.ID),
		Overloaded: s.app.Safety.Overloaded(cab.ID),
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleNamespaces(w http.ResponseWriter, req *http.Request) {
	names := make([]string, 0)
	for _, item := range s.app.NS.List() {
		names = append(names, item.Name)
	}
	writeJSON(w, http.StatusOK, map[string]any{"namespaces": names})
}

func (s *Server) handleBuildings(w http.ResponseWriter, req *http.Request) {
	namespaceID := req.URL.Query().Get("ns")
	list := s.app.Buildings.List(namespaceID)
	if namespaceID == "" {
		list = nil
		for _, namespace := range s.app.NS.List() {
			list = append(list, s.app.Buildings.List(namespace.ID)...)
		}
	}
	views := make([]BuildingView, 0, len(list))
	for _, b := range list {
		views = append(views, BuildingView{
			ID:          b.ID,
			NamespaceID: b.NamespaceID,
			BaseFloor:   b.BaseFloor,
			Floors:      len(b.Order),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"buildings": views})
}

func (s *Server) handleOpenBuilding(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Namespace string
		ID        string
		Base      int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	namespace := s.app.NS.Register(input.Namespace)
	b, err := s.app.Buildings.Open(namespace.ID, input.ID, input.Base)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"building": b.ID})
}

func (s *Server) handleAddFloor(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Number  int
		Label   string
		Service bool
	}
	if !decodeBody(w, req, &input) {
		return
	}
	b, ok := s.app.Buildings.Lookup(chi.URLParam(req, "id"))
	if !ok {
		writeError(w, http.StatusNotFound, "building not found")
		return
	}
	if err := s.app.Buildings.AddFloor(b, input.Number, input.Label, input.Service); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, cab := range s.cabins(b.ID) {
		_ = s.app.Cars.RefreshMapping(cab.ID, s.app.Buildings.FloorMap(b))
	}
	writeJSON(w, http.StatusOK, map[string]any{"floors": s.app.Buildings.FloorMap(b)})
}

func (s *Server) handleElevators(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	list := s.app.Elevators.List(buildingID)
	views := make([]map[string]any, 0, len(list))
	for _, e := range list {
		status, _ := s.app.Elevators.StatusOf(e.ID)
		available := status.Available && s.app.Elevators.Availability(e.ID)
		views = append(views, map[string]any{
			"id": e.ID, "name": e.Name, "mode": status.Mode,
			"healthy": status.Healthy, "available": available,
			"capacity": e.Attributes.Capacity,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"elevators": views})
}

func (s *Server) handleRegisterElevator(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building         string
		ID               string
		Name             string
		Capacity         int
		Speed            int
		LoadFactor       int
		EnergyPerFloor   int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	attr := elevator.NewAttributes(input.Capacity, input.Speed, input.LoadFactor, input.EnergyPerFloor)
	s.app.Elevators.Register(input.Building, input.ID, input.Name, attr)
	writeJSON(w, http.StatusOK, map[string]any{"id": input.ID})
}

func (s *Server) handleElevatorConfig(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Capacity       int
		Speed          int
		LoadFactor     int
		EnergyPerFloor int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	attr := elevator.NewAttributes(input.Capacity, input.Speed, input.LoadFactor, input.EnergyPerFloor)
	if err := s.app.Elevators.Configure(chi.URLParam(req, "id"), elevator.DefaultConfig(attr)); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"configured": chi.URLParam(req, "id")})
}

func (s *Server) handleElevatorMode(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Mode string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Elevators.MarkMode(chi.URLParam(req, "id"), input.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mode": input.Mode})
}

func (s *Server) handleCars(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	cabs := s.cabins(buildingID)
	views := make([]CarView, 0, len(cabs))
	for _, cab := range cabs {
		views = append(views, s.carView(cab))
	}
	writeJSON(w, http.StatusOK, map[string]any{"cars": views})
}

func (s *Server) handleCarMove(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Floor int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Cars.MoveToward(chi.URLParam(req, "id"), input.Floor); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"moving": chi.URLParam(req, "id")})
}

func (s *Server) handleCarStop(w http.ResponseWriter, req *http.Request) {
	if err := s.app.Cars.Stop(chi.URLParam(req, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stopped": chi.URLParam(req, "id")})
}

func (s *Server) handleCarLoad(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Riders int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Cars.Load(chi.URLParam(req, "id"), input.Riders); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"riders": s.app.Cars.Count(chi.URLParam(req, "id"))})
}

func (s *Server) handleCarUnload(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Riders int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Cars.Unload(chi.URLParam(req, "id"), input.Riders); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"riders": s.app.Cars.Count(chi.URLParam(req, "id"))})
}

func (s *Server) pageElevators(w http.ResponseWriter, req *http.Request) {
	rows := ""
	for _, b := range s.allBuildings() {
		for _, cab := range s.cabins(b.ID) {
			rows += fmt.Sprintf(
				"<tr><td>%s</td><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td><td>%s</td><td>%t</td><td>%t</td></tr>",
				cab.ID, cab.Role, cab.Floor, cab.Target, cab.Passengers, cab.LoadLimit, cab.State, cab.DoorOpen, cab.Full,
			)
		}
	}
	body := `<h2>elevators</h2>
<table>
<tr><th>轿厢</th><th>角色</th><th>楼层</th><th>目标</th><th>人数</th><th>限载</th><th>状态</th><th>开门</th><th>满载</th></tr>
` + rows + `</table>`
	s.render(w, "elevators", body)
}

func (s *Server) allBuildings() []*building.Building {
	out := []*building.Building{}
	for _, namespace := range s.app.NS.List() {
		out = append(out, s.app.Buildings.List(namespace.ID)...)
	}
	return out
}
