package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/elevators", http.StatusFound)
	})
	r.Get("/elevators", s.pageElevators)
	r.Get("/calls", s.pageCalls)
	r.Get("/dispatch", s.pageDispatch)
	r.Get("/alarms", s.pageAlarms)

	r.Get("/api/health", s.handleHealth)
	r.Get("/api/namespaces", s.handleNamespaces)
	r.Get("/api/buildings", s.handleBuildings)
	r.Post("/api/buildings", s.handleOpenBuilding)
	r.Post("/api/buildings/{id}/floors", s.handleAddFloor)
	r.Get("/api/elevators", s.handleElevators)
	r.Post("/api/elevators", s.handleRegisterElevator)
	r.Post("/api/elevators/{id}/config", s.handleElevatorConfig)
	r.Post("/api/elevators/{id}/mode", s.handleElevatorMode)
	r.Get("/api/cars", s.handleCars)
	r.Post("/api/cars/{id}/move", s.handleCarMove)
	r.Post("/api/cars/{id}/stop", s.handleCarStop)
	r.Post("/api/cars/{id}/load", s.handleCarLoad)
	r.Post("/api/cars/{id}/unload", s.handleCarUnload)
	r.Get("/api/hallcalls", s.handleHallCalls)
	r.Post("/api/hallcalls", s.handleRegisterCall)
	r.Post("/api/hallcalls/{id}/complete", s.handleCompleteCall)
	r.Post("/api/hallcalls/clear", s.handleClearFloor)
	r.Post("/api/doors/{id}/reopen", s.handleDoorReopen)
	r.Post("/api/doors/{id}/obstruct", s.handleDoorObstruct)
	r.Post("/api/doors/{id}/clear", s.handleDoorClear)
	r.Post("/api/dispatch/allocate", s.handleAllocate)
	r.Get("/api/dispatch/queue", s.handleQueue)
	r.Get("/api/dispatch/bypass", s.handleBypass)
	r.Post("/api/dispatch/batch-stop", s.handleBatchStop)
	r.Get("/api/dispatch/strategy", s.handleGetStrategy)
	r.Post("/api/dispatch/strategy", s.handleSetStrategy)
	r.Post("/api/fire/trigger", s.handleFireTrigger)
	r.Post("/api/fire/reset", s.handleFireReset)
	r.Post("/api/maintenance/start", s.handleMaintenanceStart)
	r.Post("/api/maintenance/close", s.handleMaintenanceClose)
	r.Post("/api/overload/check", s.handleOverloadCheck)
	r.Post("/api/overload/clear", s.handleOverloadClear)
	r.Post("/api/energy/sample", s.handleEnergySample)
	r.Get("/api/energy/report", s.handleEnergyReport)
	r.Get("/api/quota/policy", s.handleGetQuota)
	r.Post("/api/quota/policy", s.handleSetQuota)
	r.Get("/api/audit/events", s.handleAuditEvents)
	r.Post("/api/snapshot/save", s.handleSnapshotSave)
	r.Post("/api/snapshot/load", s.handleSnapshotLoad)
	r.Post("/api/demo/simulate", s.handleDemoSimulate)
	return r
}
