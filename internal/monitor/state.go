package monitor

import (
	"sort"
	"time"

	chserver "github.com/thomasbruninx/chisel-uds/server"
)

type Client struct {
	SessionID   string
	RemoteAddr  string
	Status      string
	Error       string
	ConnectedAt time.Time
}

type Endpoint struct {
	SessionID  string
	Descriptor string
	Status     string
	LastError  string
}

type State struct {
	snapshot chserver.MonitorSnapshot
}

func NewState() *State {
	return &State{}
}

func (s *State) SetSnapshot(snapshot chserver.MonitorSnapshot) {
	s.snapshot = snapshot
}

func (s *State) Counters() chserver.MonitorCounters {
	return s.snapshot.Counters
}

func (s *State) Clients() []Client {
	out := make([]Client, 0, len(s.snapshot.Sessions))
	for _, sess := range s.snapshot.Sessions {
		out = append(out, Client{
			SessionID:   sess.SessionID,
			RemoteAddr:  sess.RemoteAddr,
			Status:      string(sess.Status),
			Error:       sess.Error,
			ConnectedAt: sess.ConnectedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].SessionID < out[j].SessionID
	})
	return out
}

func (s *State) Endpoints() []Endpoint {
	out := make([]Endpoint, 0, len(s.snapshot.Endpoints))
	for _, e := range s.snapshot.Endpoints {
		out = append(out, Endpoint{
			SessionID:  e.SessionID,
			Descriptor: e.Descriptor,
			Status:     string(e.Status),
			LastError:  e.LastError,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SessionID == out[j].SessionID {
			return out[i].Descriptor < out[j].Descriptor
		}
		return out[i].SessionID < out[j].SessionID
	})
	return out
}
