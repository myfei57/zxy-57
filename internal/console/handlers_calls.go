package console

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"elevgroup/internal/hallcall"
)

func (s *Server) callView(call *hallcall.Call) CallView {
	return CallView{
		ID:        call.ID,
		Building:  call.BuildingID,
		Floor:     call.Floor,
		Direction: call.Direction,
		Priority:  call.Priority,
		Source:    call.Source,
		Assigned:  call.Assigned,
		CreatedAt: call.CreatedAt.Format("15:04:05"),
		ExpiresAt: call.ExpiresAt.Format("15:04:05"),
	}
}

func (s *Server) handleHallCalls(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	active := s.app.Hall.Active(buildingID)
	views := make([]CallView, 0, len(active))
	for _, call := range active {
		views = append(views, s.callView(call))
	}
	writeJSON(w, http.StatusOK, map[string]any{"calls": views, "windows": s.app.Hall.Windows(buildingID)})
}

func (s *Server) handleRegisterCall(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building      string
		Floor         int
		Direction     string
		Priority      bool
		WindowSeconds int
		Source        string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	b, ok := s.app.Buildings.Lookup(input.Building)
	if !ok {
		writeError(w, http.StatusNotFound, "building not found")
		return
	}
	if !s.app.Buildings.Validate(b, input.Floor) {
		writeError(w, http.StatusBadRequest, "floor does not exist in building")
		return
	}
	call, err := s.app.Hall.Register(
		input.Building,
		input.Floor,
		input.Direction,
		input.Source,
		input.Priority,
		time.Duration(input.WindowSeconds)*time.Second,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.callView(call))
}

func (s *Server) handleCompleteCall(w http.ResponseWriter, req *http.Request) {
	if err := s.app.Hall.Complete(chi.URLParam(req, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.app.Dispatch.ResetOrder(chi.URLParam(req, "id"))
	writeJSON(w, http.StatusOK, map[string]any{"completed": chi.URLParam(req, "id")})
}

func (s *Server) handleClearFloor(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
		Floor    int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	s.app.Hall.ClearFloor(input.Building, input.Floor)
	writeJSON(w, http.StatusOK, map[string]any{"cleared": input.Floor})
}

func (s *Server) handleDoorReopen(w http.ResponseWriter, req *http.Request) {
	if err := s.app.Doors.Reopen(chi.URLParam(req, "id")); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"door": "open"})
}

func (s *Server) handleDoorObstruct(w http.ResponseWriter, req *http.Request) {
	s.app.Doors.Obstruct(chi.URLParam(req, "id"))
	writeJSON(w, http.StatusOK, map[string]any{"blocked": true})
}

func (s *Server) handleDoorClear(w http.ResponseWriter, req *http.Request) {
	s.app.Doors.ClearObstruction(chi.URLParam(req, "id"))
	writeJSON(w, http.StatusOK, map[string]any{"blocked": false})
}

func (s *Server) pageCalls(w http.ResponseWriter, req *http.Request) {
	rows := ""
	b, ok := s.firstBuilding()
	if ok {
		for _, call := range s.app.Hall.Active(b.ID) {
			rows += fmt.Sprintf(
				"<tr><td>%s</td><td>%dF</td><td>%s</td><td>%t</td><td>%s</td><td>%s</td></tr>",
				call.ID, call.Floor, call.Direction, call.Priority, call.Source, call.Assigned,
			)
		}
	}
	body := `<h2>calls</h2>
<table>
<tr><th>厅召</th><th>楼层</th><th>方向</th><th>优先</th><th>来源</th><th>分配轿厢</th></tr>
` + rows + `</table>`
	s.render(w, "calls", body)
}
