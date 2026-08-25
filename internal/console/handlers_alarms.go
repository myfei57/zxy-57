package console

import (
	"fmt"
	"net/http"

	"elevgroup/internal/quota"
	"elevgroup/internal/store"
)

func (s *Server) handleFireTrigger(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Safety.Fire(input.Building); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"fire": true})
}

func (s *Server) handleFireReset(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	s.app.Safety.ResetFire(input.Building)
	writeJSON(w, http.StatusOK, map[string]any{"fire": false})
}

func (s *Server) handleMaintenanceStart(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Car      string
		WorkOrder string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Safety.MaintenanceStart(input.Car, input.WorkOrder); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locked": s.app.Safety.Locked(input.Car)})
}

func (s *Server) handleMaintenanceClose(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Car      string
		WorkOrder string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Safety.MaintenanceClose(input.Car, input.WorkOrder); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"locked": s.app.Safety.Locked(input.Car)})
}

func (s *Server) handleEnergySample(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Car      string
		Building string
		Delta    int
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Energy.Sample(input.Car, input.Building, input.Delta); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reading": s.app.Energy.Meter(input.Car)})
}

func (s *Server) handleEnergyReport(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	if buildingID == "" {
		if b, ok := s.firstBuilding(); ok {
			buildingID = b.ID
		}
	}
	report := s.app.Energy.Report(buildingID)
	writeJSON(w, http.StatusOK, map[string]any{
		"report": report,
		"cap":    s.app.Energy.Cap(),
	})
}

func (s *Server) handleGetQuota(w http.ResponseWriter, req *http.Request) {
	buildingID := req.URL.Query().Get("building")
	if buildingID == "" {
		if b, ok := s.firstBuilding(); ok {
			buildingID = b.ID
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policy":    s.app.Quota.Policy(buildingID),
		"ledger":    s.app.Quota.Ledger(buildingID),
		"remaining": s.remainingByCar(buildingID),
	})
}

func (s *Server) handleSetQuota(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
		Policy   quota.Policy
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Quota.ApplyPolicy(input.Building, input.Policy); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.app.Quota.Policy(input.Building))
}

func (s *Server) handleAuditEvents(w http.ResponseWriter, req *http.Request) {
	scope := req.URL.Query().Get("scope")
	events := s.app.Audit.Snapshot()
	count := len(events)
	last, hasLast := s.app.Audit.Last("")
	if scope != "" {
		events = s.app.Audit.Trail(scope)
		count = s.app.Audit.Count(scope)
		last, hasLast = s.app.Audit.Last(scope)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events":   events,
		"count":    count,
		"last":     last,
		"has_last": hasLast,
	})
}

func (s *Server) handleSnapshotSave(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Building string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	b, ok := s.app.Buildings.Lookup(input.Building)
	if !ok {
		writeError(w, http.StatusNotFound, "building not found")
		return
	}
	snap := store.Snapshot{BuildingID: b.ID, Floors: s.app.Buildings.FloorMap(b)}
	for _, cab := range s.cabins(b.ID) {
		snap.Cars = append(snap.Cars, store.CarState{
			ID: cab.ID, Role: cab.Role, Floor: cab.Floor, Passengers: cab.Passengers,
		})
	}
	if err := s.app.Store.SaveSnapshot(snap); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": len(snap.Cars), "files": len(s.app.Store.Keys())})
}

func (s *Server) handleOverloadCheck(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Car string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	if err := s.app.Safety.Overload(input.Car); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"overloaded": s.app.Safety.Overloaded(input.Car)})
}

func (s *Server) handleOverloadClear(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Car string
	}
	if !decodeBody(w, req, &input) {
		return
	}
	s.app.Safety.ClearOverload(input.Car)
	writeJSON(w, http.StatusOK, map[string]any{"overloaded": false})
}

func (s *Server) handleSnapshotLoad(w http.ResponseWriter, req *http.Request) {
	snap, ok := s.app.Store.LoadSnapshot()
	if !ok {
		writeError(w, http.StatusNotFound, "no snapshot")
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleDemoSimulate(w http.ResponseWriter, req *http.Request) {
	b, ok := s.firstBuilding()
	if !ok {
		writeError(w, http.StatusBadRequest, "no building")
		return
	}
	summary := map[string]int{}
	_ = s.app.Cars.MoveToward("car-2", 8)
	err := s.app.Doors.Reopen("car-2")
	if err != nil {
		summary["reopen_while_moving_rejected"]++
	}
	_ = s.app.Cars.Stop("car-2")
	if err := s.app.Doors.Reopen("car-2"); err == nil {
		summary["reopen_after_stop"]++
	}
	_ = s.app.Cars.Load("car-2", 20)
	if s.app.Dispatch.BypassVerdict("car-2") {
		summary["fullcar_bypass"]++
	}
	if err := s.app.Safety.Overload("car-2"); err == nil {
		summary["overload_checked"]++
	}
	_, _ = s.app.Hall.Register(b.ID, 5, "up", "demo", false, 0)
	_, _ = s.app.Hall.Register(b.ID, 12, "down", "demo", false, 0)
	if err := s.app.Safety.Fire(b.ID); err == nil {
		summary["fire_return"]++
	}
	s.app.Safety.ResetFire(b.ID)
	if err := s.app.Safety.MaintenanceStart("car-3", "WO-DEMO-1"); err == nil {
		summary["maintenance_start"]++
	}
	if err := s.app.Safety.MaintenanceClose("car-3", "WO-DEMO-1"); err == nil {
		summary["maintenance_close"]++
	}
	_ = s.app.Energy.Sample("car-1", b.ID, 25)
	_ = s.app.Energy.Sample("car-2", b.ID, 18)
	_ = s.app.Audit.Record(b.ID, "demo.complete", b.ID, "simulation finished")
	stopped, err := s.app.Dispatch.BatchStop(b.ID)
	if err == nil {
		summary["batch_stopped"] = len(stopped)
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) alarmView() AlarmView {
	view := AlarmView{}
	b, ok := s.firstBuilding()
	if !ok {
		return view
	}
	view.Fire = s.app.Safety.FireState(b.ID)
	view.Calls = s.app.Hall.Count(b.ID)
	for _, cab := range s.cabins(b.ID) {
		if s.app.Safety.Locked(cab.ID) {
			view.Locked = append(view.Locked, cab.ID)
		}
		if s.app.Safety.Inspection(cab.ID) {
			view.Inspection = append(view.Inspection, cab.ID)
		}
		if s.app.Safety.Overloaded(cab.ID) {
			view.Overloaded = append(view.Overloaded, cab.ID)
		}
	}
	view.WorkOrders = len(s.app.Store.ListWorkOrders(b.ID))
	view.EnergyUsed = s.app.Energy.Report(b.ID).Total
	return view
}

func (s *Server) pageAlarms(w http.ResponseWriter, req *http.Request) {
	view := s.alarmView()
	status := "正常"
	if view.Fire || len(view.Locked) > 0 || len(view.Overloaded) > 0 {
		status = "告警"
	}
	body := `<h2>alarms</h2>
<p>整体状态：<span class="badge ` + statusClass(view) + `">` + status + `</span></p>
<p>消防联动：` + fmt.Sprint(view.Fire) + `</p>
<p>活跃厅召：` + fmt.Sprint(view.Calls) + `</p>
<p>维保锁定轿厢：` + fmt.Sprint(view.Locked) + `</p>
<p>检修轿厢：` + fmt.Sprint(view.Inspection) + `</p>
<p>超载轿厢：` + fmt.Sprint(view.Overloaded) + `</p>
<p>工单数：` + fmt.Sprint(view.WorkOrders) + `</p>
<p>能耗累计：` + fmt.Sprint(view.EnergyUsed) + `</p>`
	s.render(w, "alarms", body)
}

func statusClass(view AlarmView) string {
	if view.Fire || len(view.Locked) > 0 || len(view.Overloaded) > 0 {
		return "bad"
	}
	return "ok"
}
