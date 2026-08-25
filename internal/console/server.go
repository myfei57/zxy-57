package console

import (
	"context"
	"net"
	"net/http"
	"time"

	"elevgroup/internal/audit"
	"elevgroup/internal/building"
	"elevgroup/internal/car"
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

type App struct {
	NS        *ns.Registry
	Buildings *building.Service
	Elevators *elevator.Service
	Cars      *car.Service
	Doors     *door.Service
	Hall      *hallcall.Service
	Dispatch  *dispatch.Service
	Safety    *safety.Service
	Energy    *energy.Service
	Quota     *quota.Service
	Audit     *audit.Service
	Store     *store.Service
}

type Server struct {
	app    *App
	addr   string
	server *http.Server
	router http.Handler
}

func NewServer(app *App, addr string) *Server {
	s := &Server{app: app, addr: addr}
	s.router = s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) Addr() string {
	return s.addr
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.server = &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		_ = s.server.Serve(listener)
	}()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}
	return s.server.Shutdown(ctx)
}
