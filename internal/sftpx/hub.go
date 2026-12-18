package sftpx

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/i18n"
)

// DefaultMaxTransfers is how many transfers run at the same time; the rest wait for a slot.
const DefaultMaxTransfers = 3

// TransferEvent is the payload of "sftp:progress".
type TransferEvent struct {
	ID      string `json:"id"`
	Session string `json:"session"`
	State   string `json:"state"` // running | done | error | cancelled
	Name    string `json:"name"`
	Done    int64  `json:"done"`
	Total   int64  `json:"total"`
	Index   int    `json:"index"` // item being sent, 1-based
	Count   int    `json:"count"`
	Message string `json:"message"`
	// Kind is "upload" or "download". Remote and Local say what is being moved, so that the
	// frontend can list finished transfers and repeat them. Download: Remote is the remote
	// source path, Local the local destination. Upload: Remote is the remote destination
	// directory given to Upload, Local the local path of the item being sent. They are set
	// on every event of a transfer.
	Kind   string `json:"kind"`
	Remote string `json:"remote"`
	Local  string `json:"local"`
}

// WorkFunc moves item i of a transfer.
type WorkFunc func(ctx context.Context, c *Client, item int, prog ProgressFunc) error

// Hub keeps one SFTP client per terminal session (it rides on the session's SSH connection, so
// no second login is needed), the running transfers and the remote files opened in an
// external editor. It knows nothing about the window: events leave through Emit.
type Hub struct {
	// SSH returns the SSH client of a connected session.
	SSH func(sid string) (*ssh.Client, error)
	// Emit delivers an event ("sftp:progress", "sftp:edit") to the frontend; it must not block long.
	Emit func(name string, payload any)
	// Editor returns the program chosen for editing remote files ("" = the system's choice).
	Editor func() string
	// MaxTransfers limits the transfers that run at once (DefaultMaxTransfers when 0).
	MaxTransfers int

	semOnce sync.Once
	sem     chan struct{}

	mu        sync.Mutex
	clients   map[string]*Client
	transfers map[string]hubTransfer
	edits     map[string]*editSession
}

type hubTransfer struct {
	sid    string
	cancel context.CancelFunc
}

func (h *Hub) emit(name string, payload any) {
	if h.Emit != nil {
		h.Emit(name, payload)
	}
}

func (h *Hub) slots() chan struct{} {
	h.semOnce.Do(func() {
		n := h.MaxTransfers
		if n <= 0 {
			n = DefaultMaxTransfers
		}
		h.sem = make(chan struct{}, n)
	})
	return h.sem
}

// Client returns the SFTP client of a session, opening it on first use. The network round trip
// of opening runs without h.mu, so a slow server cannot stall every other SFTP call.
func (h *Hub) Client(sid string) (*Client, error) {
	h.mu.Lock()
	c := h.clients[sid]
	h.mu.Unlock()
	if c != nil {
		return c, nil
	}
	conn, err := h.SSH(sid)
	if err != nil {
		return nil, err
	}
	c, err = New(conn)
	if err != nil {
		return nil, err
	}

	h.mu.Lock()
	if cur := h.clients[sid]; cur != nil { // another call was faster: use its client
		h.mu.Unlock()
		_ = c.Close()
		return cur, nil
	}
	if _, err := h.SSH(sid); err != nil { // the session ended meanwhile (Drop already ran)
		h.mu.Unlock()
		_ = c.Close()
		return nil, err
	}
	if h.clients == nil {
		h.clients = map[string]*Client{}
	}
	h.clients[sid] = c
	h.mu.Unlock()
	return c, nil
}

// Drop forgets everything of an ended session: its transfers are cancelled, its editors stop.
func (h *Hub) Drop(sid string) {
	h.mu.Lock()
	c := h.clients[sid]
	delete(h.clients, sid)
	var cancels []context.CancelFunc
	for _, t := range h.transfers {
		if t.sid == sid {
			cancels = append(cancels, t.cancel)
		}
	}
	for _, e := range h.edits {
		if e.sid == sid {
			cancels = append(cancels, e.cancel)
		}
	}
	h.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	if c != nil {
		_ = c.Close()
	}
}

// CloseAll drops every session (application shutdown).
func (h *Hub) CloseAll() {
	h.mu.Lock()
	sids := make([]string, 0, len(h.clients))
	for sid := range h.clients {
		sids = append(sids, sid)
	}
	h.mu.Unlock()
	for _, sid := range sids {
		h.Drop(sid)
	}
}

// Start runs count items one after another in the background and returns the transfer ID.
// item(i) gives the remote and local path of item i for the events. At most MaxTransfers
// transfers work at the same time; a waiting one shows as running with no progress yet.
func (h *Hub) Start(sid, kind string, count int, item func(i int) (remote, local string), work WorkFunc) (string, error) {
	c, err := h.Client(sid)
	if err != nil {
		return "", err
	}
	id := randHex(8)
	ctx, cancel := context.WithCancel(context.Background())
	h.mu.Lock()
	if h.transfers == nil {
		h.transfers = map[string]hubTransfer{}
	}
	h.transfers[id] = hubTransfer{sid: sid, cancel: cancel}
	h.mu.Unlock()

	go h.run(ctx, cancel, c, id, sid, kind, count, item, work)
	return id, nil
}

// run is the goroutine of one transfer. The progress callback can still be called by a copy that
// was abandoned after a cancellation, so every change of the event and every emit happens under
// mu and nothing is emitted after the final event.
func (h *Hub) run(ctx context.Context, cancel context.CancelFunc, c *Client, id, sid, kind string, count int,
	item func(i int) (remote, local string), work WorkFunc) {
	var mu sync.Mutex
	closed := false
	ev := TransferEvent{ID: id, Session: sid, State: "running", Count: count, Kind: kind}
	ev.Remote, ev.Local = item(0)

	finish := func(state, msg string) {
		mu.Lock()
		defer mu.Unlock()
		if closed {
			return
		}
		closed = true
		ev.State, ev.Message = state, msg
		h.emit("sftp:progress", ev)
	}
	defer func() {
		if r := recover(); r != nil {
			// A bug in a transfer must not take the program down or leave the panel spinning.
			finish("error", i18n.T("sftp.panic", r))
		}
		cancel()
		h.mu.Lock()
		delete(h.transfers, id)
		h.mu.Unlock()
	}()

	mu.Lock()
	h.emit("sftp:progress", ev)
	mu.Unlock()

	slots := h.slots()
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		finish("cancelled", "")
		return
	}

	for i := 0; i < count; i++ {
		remote, local := item(i) // outside mu: a panic here must not leave it locked for the recover
		mu.Lock()
		ev.Index = i + 1
		ev.Remote, ev.Local = remote, local
		mu.Unlock()
		err := work(ctx, c, i, func(p Progress) {
			mu.Lock()
			defer mu.Unlock()
			if closed {
				return
			}
			ev.Name, ev.Done, ev.Total = p.Name, p.Done, p.Total
			h.emit("sftp:progress", ev)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				finish("cancelled", "")
				return
			}
			msg := err.Error()
			if count > 1 {
				msg = i18n.T("sftp.item_error", filepath.Base(local), err)
			}
			finish("error", msg)
			return
		}
	}
	finish("done", "")
}

// Download copies a remote file or folder to localPath in the background and returns the transfer ID.
func (h *Hub) Download(sid, remote, localPath string) (string, error) {
	return h.Start(sid, "download", 1, func(int) (string, string) { return remote, localPath },
		func(ctx context.Context, c *Client, _ int, prog ProgressFunc) error {
			return c.Download(ctx, remote, localPath, prog)
		})
}

// Upload sends local files or folders into the remote directory in the background.
func (h *Hub) Upload(sid, remoteDir string, paths []string) (string, error) {
	if len(paths) == 0 {
		return "", nil
	}
	return h.Start(sid, "upload", len(paths), func(i int) (string, string) { return remoteDir, paths[i] },
		func(ctx context.Context, c *Client, i int, prog ProgressFunc) error {
			return c.Upload(ctx, paths[i], remoteDir, prog)
		})
}

// Cancel stops a running transfer.
func (h *Hub) Cancel(id string) {
	h.mu.Lock()
	t, ok := h.transfers[id]
	h.mu.Unlock()
	if ok {
		t.cancel()
	}
}

// transferCount is the number of registered transfers (tests).
func (h *Hub) transferCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.transfers)
}
