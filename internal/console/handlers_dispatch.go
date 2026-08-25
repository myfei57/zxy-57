package console

import (
	"fmt"
	"net/http"
	"time"

	"elevgroup/internal/dispatch"
)

func (s *Server) handleAllocate(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building      string
		Floor         int
		Direction     string
		Priority      bool
		WindowSeconds int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	call, err := s.app.Hall.Register(
		input.Building,
		input.Floor,
		input.Direction,
		"api",
		input.Priority,
		time.Duration(input.WindowSeconds)*time.Second,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"call_id": call.ID, "assigned": call.Assigned})
}

func (s *Server) handleQueue(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	if buildingID == "" {
		if b, ok := s.firstBuilding(); ok {
			buildingID = b.ID
		}
	}
	queue := s.app.Dispatch.Queue(buildingID)
	views := make([]CallView, 0, len(queue))
	for i := range queue {
		views = append(views, s.callView(&queue[i]))
	}
	strategy := s.app.Dispatch.Strategy()
	view := QueueView{Building: buildingID, Calls: views, Strategy: strategy.Name}
	deferred := false
	for _, call := range queue {
		if s.app.Dispatch.DeferOrdinary(call) {
			deferred = true
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"building":  view.Building,
		"calls":     view.Calls,
		"strategy":  view.Strategy,
		"deferred":  deferred,
		"remaining": s.remainingByCar(buildingID),
	})
}

func (s *Server) handleBypass(w http.ResponseWriter, req *http.Request) {
	carID := req.URL.Query().Get("car")
	writeJSON(w, http.StatusOK, map[string]any{"car": carID, "bypass": s.app.Dispatch.BypassVerdict(carID)})
}

func (s *Server) handleBatchStop(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	stopped, err := s.app.Dispatch.BatchStop(input.Building)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stopped": stopped})
}

func (s *Server) handleGetStrategy(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, s.app.Dispatch.Strategy())
}

func (s *Server) handleSetStrategy(w http.ResponseWriter, req *http.Request) {
	var input dispatch.Strategy
	if !decodeBody(w, req, &input) {
		return
	}
	s.app.Dispatch.SetStrategy(input)
	writeJSON(w, http.StatusOK, s.app.Dispatch.Strategy())
}

func (s *Server) pageDispatch(w http.ResponseWriter, req *http.Request) {
	rows := ""
	b, ok := s.firstBuilding()
	if ok {
		for _, call := range s.app.Dispatch.Queue(b.ID) {
			rows += fmt.Sprintf(
				"<tr><td>%s</td><td>%dF</td><td>%s</td><td>%t</td><td>%s</td></tr>",
				call.ID, call.Floor, call.Direction, call.Priority, call.Assigned,
			)
		}
	}
	body := `<h2>dispatch</h2>
<p>策略：` + s.app.Dispatch.Strategy().Name + `</p>
<table>
<tr><th>厅召</th><th>楼层</th><th>方向</th><th>优先</th><th>分配轿厢</th></tr>
` + rows + `</table>`
	s.render(w, "dispatch", body)
}
