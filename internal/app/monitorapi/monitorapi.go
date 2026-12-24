// Package monitorapi is the part of the frontend API that measures the load of connected servers. The work is
// done by package monitor.
//
// Service is embedded in app.App: its exported methods are the API.
package monitorapi

import "jumpossh/internal/monitor"

// Service serves the measurements.
type Service struct {
	hub *monitor.Hub
}

// New creates the service.
func New(hub *monitor.Hub) *Service { return &Service{hub: hub} }

// PollLoad starts one measurement of each of these servers that is connected and returns the connected ones.
// The results come as "monitor:sample" events; a server that cannot be measured sends none.
func (s *Service) PollLoad(serverIDs []string) []string { return s.hub.Poll(serverIDs) }
