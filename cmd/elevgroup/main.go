package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
	"elevgroup/internal/console"
	"elevgroup/internal/dispatch"
	"elevgroup/internal/door"
	"elevgroup/internal/elevator"
	"elevgroup/internal/energy"
	"elevgroup/internal/hallcall"
	"elevgroup/internal/ns"
	"elevgroup/internal/quota"
	"elevgroup/internal/safety"
	"elevgroup/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataDir := flag.String("data", "data", "persistence directory")
	flag.Parse()

	clock := time.Now
	st := store.NewService(*dataDir, clock)
	reg := ns.NewRegistry()
	buildings := building.NewService(building.NewRegistry())
	elevators := elevator.NewService()
	auditSvc := audit.NewService(st, clock)
	cars := car.NewService(nil, buildings, auditSvc, nil)
	doors := door.NewService(cars)
	cars.AttachDoors(doors)
	hall := hallcall.NewService(clock)
	quotas := quota.NewService(auditSvc)
	dispatchSvc := dispatch.NewService(cars, hall, quotas, auditSvc)
	hall.Attach(dispatchSvc, dispatchSvc)
	cars.AttachOrder(dispatchSvc)
	safetySvc := safety.NewService(cars, hall, st, auditSvc, clock)
	energySvc := energy.NewService(100000, st, auditSvc)

	app := &console.App{
		NS:        reg,
		Buildings: buildings,
		Elevators: elevators,
		Cars:      cars,
		Doors:     doors,
		Hall:      hall,
		Dispatch:  dispatchSvc,
		Safety:    safetySvc,
		Energy:    energySvc,
		Quota:     quotas,
		Audit:     auditSvc,
		Store:     st,
	}
	bootstrap(app, st)

	srv := console.NewServer(app, *addr)
	if err := srv.Start(); err != nil {
		log.Fatalf("start server: %v", err)
	}
	log.Printf("elevgroup listening on %s", srv.Addr())
	log.Printf("data dir: %s", st.Dir())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func bootstrap(app *console.App, st *store.Service) {
	namespace := app.NS.Register("tower-a")
	b, err := app.Buildings.Open(namespace.ID, "b-1", 1)
	if err != nil {
		log.Fatalf("open building: %v", err)
	}
	scope := ns.Scope{NamespaceID: namespace.ID, BuildingID: b.ID}
	if !scope.Valid(app.NS) {
		log.Fatalf("invalid scope: %s", scope.Key())
	}
	for floor := 1; floor <= 17; floor++ {
		label := strconv.Itoa(floor) + "F"
		if err := app.Buildings.AddFloor(b, floor, label, floor == 1); err != nil {
			log.Fatalf("add floor: %v", err)
		}
	}
	_ = app.Quota.ApplyPolicy(b.ID, quota.DefaultPolicy())
	app.Safety.SetBaseFloor(b.ID, 1)
	floors := app.Buildings.FloorMap(b)
	attr := elevator.NewAttributes(20, 4, 100, 3)
	roles := []string{"main", "backup", "backup"}
	names := []string{"一号梯", "二号梯", "三号梯"}
	for i, role := range roles {
		elevatorID := "e-" + strconv.Itoa(i+1)
		app.Elevators.Register(b.ID, elevatorID, names[i], attr)
		carID := "car-" + strconv.Itoa(i+1)
		app.Cars.New(b.ID, carID, elevatorID, role, 1, attr.FullCount())
		app.Doors.New(carID)
		_ = app.Cars.RefreshMapping(carID, floors)
	}
	app.Dispatch.Attach(b.ID, []string{"car-1", "car-2", "car-3"})
	call, err := app.Hall.Register(b.ID, 9, "down", "warmup", false, 0)
	if err == nil {
		_, _ = app.Dispatch.AnswerCall(call.Assigned, call.ID)
		_ = app.Cars.MoveToward(call.Assigned, 9)
		_ = app.Cars.Stop(call.Assigned)
		_ = app.Cars.Load(call.Assigned, 6)
		_ = app.Cars.Unload(call.Assigned, 6)
	}
	_ = app.Energy.Sample("car-1", b.ID, attr.EnergyStep()*4)
	_ = app.Energy.Sample("car-2", b.ID, attr.EnergyStep()*3)
	app.Hall.ClearAll(b.ID)
	snap := store.Snapshot{
		BuildingID: b.ID,
		Floors:     app.Buildings.FloorMap(b),
		SavedAt:    time.Now(),
	}
	for _, c := range app.Cars.List(b.ID) {
		snap.Cars = append(snap.Cars, store.CarState{
			ID:         c.ID,
			Role:       c.Role,
			Floor:      c.Floor,
			Passengers: c.Passengers,
		})
	}
	_ = app.Store.SaveSnapshot(snap)
}
