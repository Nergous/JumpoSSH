package app

import (
	"errors"

	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
	"jumpossh/internal/session"
	"jumpossh/internal/sshchain"
)

// --- sessions ------------------------------------------------------------------

// Connect starts a connection to the server with the given ID. The caller chooses the session
// ID so it can listen for events before the call returns.
func (a *App) Connect(sid, serverID string, rows, cols int, auto bool) error {
	cfg, err := a.cat.Load()
	if err != nil {
		return err
	}
	srv, ok := a.serverByID(cfg, serverID)
	if !ok {
		return errors.New(i18n.T("app.server_not_found"))
	}
	hops, _ := cfg.RouteOf(srv)
	jumps := make([]sshchain.Hop, 0, len(hops))
	for _, h := range hops {
		jumps = append(jumps, hopOf(h))
	}
	a.tn.Open(sid, serverID)
	return a.mgr.Connect(session.ConnectRequest{ID: sid, Server: serverID, Jumps: jumps, Target: hopOf(srv.Endpoint), Rows: rows, Cols: cols, Auto: auto})
}

func hopOf(e catalog.Endpoint) sshchain.Hop {
	return sshchain.Hop{Host: e.Host, User: e.User, Port: e.Port, Password: e.Password, Auth: e.Auth, KeyPath: e.KeyPath}
}

// Write sends keyboard input of a pane to its remote shell.
func (a *App) Write(sid, data string) { a.mgr.Write(sid, data) }

// Resize changes the remote PTY size.
func (a *App) Resize(sid string, rows, cols int) { a.mgr.Resize(sid, rows, cols) }

// Ack tells that the frontend has drawn n bytes of terminal output.
func (a *App) Ack(sid string, n int) { a.mgr.Ack(sid, n) }

// Close ends a session (also while it is still connecting).
func (a *App) Close(sid string) { a.mgr.Close(sid) }

// AnswerPrompt delivers the user's answer to a pending prompt.
func (a *App) AnswerPrompt(id string, answers []string, ok bool) { a.mgr.AnswerPrompt(id, answers, ok) }
