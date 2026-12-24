package app

import "jumpossh/internal/session"

// --- the way of a connection -----------------------------------------------------

// Routes returns the way of every running session: its jump hosts and its server with their state and latency.
// Changes come as "route:state" events; a session that has failed keeps its last one there.
func (a *App) Routes() []session.Trace { return a.mgr.Traces() }

// MeasureRoutes measures the latency to every hop of these sessions over their open connections.
func (a *App) MeasureRoutes(sids []string) { a.mgr.Measure(sids) }
