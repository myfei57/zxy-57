package audit

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID     string
	Scope  string
	Action string
	Target string
	Seq    int
	At     time.Time
	Detail string
}

type EventStore interface {
	Persist(key string, data []byte) error
	Load(key string) ([]byte, bool)
}

type Service struct {
	mu     sync.Mutex
	events []Event
	stores EventStore
	clock  func() time.Time
	seq    int
}

func NewService(stores EventStore, clock func() time.Time) *Service {
	return &Service{stores: stores, clock: clock}
}

func (s *Service) Record(scope, action, target, detail string) Event {
	s.mu.Lock()
	s.seq++
	event := Event{
		ID:     uuid.NewString(),
		Scope:  scope,
		Action: action,
		Target: target,
		Seq:    s.seq,
		At:     s.clock(),
		Detail: detail,
	}
	s.events = append(s.events, event)
	events := append([]Event(nil), s.events...)
	s.mu.Unlock()
	data, err := json.Marshal(events)
	if err == nil {
		_ = s.stores.Persist("audit.json", data)
	}
	return event
}
