package sftpx

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"jumpossh/internal/i18n"
)

// Remote files opened in an external editor: the file is downloaded into a private temporary
// folder, opened with the program the system associates with it and uploaded back (atomically,
// with its old permissions) every time it is saved.

const (
	// maxEditSize is the largest file that is opened this way.
	maxEditSize = 20 << 20
	// editMaxAge ends a forgotten watch.
	editMaxAge = 12 * time.Hour
)

// editPoll is how often the local copy is checked for changes (a variable for tests).
var editPoll = time.Second

// EditEvent is the payload of "sftp:edit".
type EditEvent struct {
	ID      string `json:"id"`
	Session string `json:"session"`
	Name    string `json:"name"`
	Remote  string `json:"remote"`
	// State is watching | uploading | uploaded | conflict | error | stopped.
	State   string `json:"state"`
	Message string `json:"message"`
}

type editSession struct {
	sid    string
	cancel context.CancelFunc
}

// openFile opens a file with the program the system associates with it (a variable for tests).
var openFile = func(p string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", p)
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // reap the helper process
	return nil
}

// openWith opens a file in the program the user chose: a path or a name found on PATH (a variable
// for tests). The file is only an argument; nothing is run through a shell.
var openWith = func(editor, p string) error {
	prog, err := exec.LookPath(editor)
	if err != nil {
		return errors.New(i18n.T("sftp.edit_no_editor", editor))
	}
	cmd := exec.Command(prog, p)
	if err := cmd.Start(); err != nil {
		return errors.New(i18n.T("sftp.edit_editor_failed", editor, err))
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

var (
	// Files that the system would run instead of showing. A remote server decides the name, so
	// these are never handed to the shell, however the user asked for them.
	blockedExtWindows = setOf(".exe", ".com", ".bat", ".cmd", ".msi", ".msp", ".scr", ".pif", ".ps1", ".psm1", ".psd1",
		".vbs", ".vbe", ".js", ".jse", ".wsf", ".wsh", ".hta", ".lnk", ".url", ".reg", ".cpl", ".jar", ".dll", ".sys",
		".inf", ".scf", ".application", ".gadget", ".msc")
	blockedExtOther = setOf(".desktop", ".appimage", ".run", ".command")
)

func setOf(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

// blockedForEdit reports whether the file name is one the system may run when it is opened.
func blockedForEdit(name string, windows bool) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if windows {
		return blockedExtWindows[ext]
	}
	return blockedExtOther[ext]
}

// EditRemote downloads a remote file, opens it in the editor the system associates with its type
// and uploads it back whenever it is saved. It returns the ID of the watch; progress is reported
// with "sftp:edit" events.
func (h *Hub) EditRemote(sid, remote string) (string, error) {
	c, err := h.Client(sid)
	if err != nil {
		return "", err
	}
	fi, err := c.sc.Stat(remote)
	if err != nil {
		return "", fmt.Errorf("sftp stat %s: %w", remote, err)
	}
	if !fi.Mode().IsRegular() {
		return "", errors.New(i18n.T("sftp.edit_not_file", remote))
	}
	if fi.Size() > maxEditSize {
		return "", errors.New(i18n.T("sftp.edit_too_big", remote, maxEditSize>>20))
	}
	name := path.Base(path.Clean(remote))
	if err := checkName(name, isWindows); err != nil {
		return "", err
	}
	// The system opens a file by running it when its type is executable; a program the user chose
	// only receives the file as an argument, so every type may be edited with it.
	editor := ""
	if h.Editor != nil {
		editor = h.Editor()
	}
	if editor == "" && blockedForEdit(name, isWindows) {
		return "", errors.New(i18n.T("sftp.edit_blocked", name))
	}

	dir, err := os.MkdirTemp("", "jumpossh-edit-") // owner-only
	if err != nil {
		return "", err
	}
	local := filepath.Join(dir, name)
	ctx, cancel := context.WithTimeout(context.Background(), editMaxAge)
	if err := c.Download(ctx, remote, local, nil); err != nil {
		cancel()
		_ = os.RemoveAll(dir)
		return "", err
	}
	st, err := os.Stat(local)
	if err == nil {
		if editor != "" {
			err = openWith(editor, local)
		} else {
			err = openFile(local)
		}
	}
	if err != nil {
		cancel()
		_ = os.RemoveAll(dir)
		return "", err
	}

	id := randHex(8)
	h.mu.Lock()
	if h.edits == nil {
		h.edits = map[string]*editSession{}
	}
	h.edits[id] = &editSession{sid: sid, cancel: cancel}
	h.mu.Unlock()

	w := &editWatch{
		h: h, c: c, ctx: ctx, dir: dir, local: local, remote: remote,
		ev:       EditEvent{ID: id, Session: sid, Name: name, Remote: remote},
		perm:     fi.Mode().Perm(),
		remoteAt: fileStamp{fi.ModTime(), fi.Size()},
		localAt:  fileStamp{st.ModTime(), st.Size()},
	}
	go w.run()
	return id, nil
}

// StopEdit ends the watch of an edited file (a change saved a moment ago is still uploaded).
func (h *Hub) StopEdit(id string) {
	h.mu.Lock()
	e := h.edits[id]
	h.mu.Unlock()
	if e != nil {
		e.cancel()
	}
}

type fileStamp struct {
	mod  time.Time
	size int64
}

func (a fileStamp) equal(b fileStamp) bool { return a.size == b.size && a.mod.Equal(b.mod) }

type editWatch struct {
	h      *Hub
	c      *Client
	ctx    context.Context
	dir    string
	local  string
	remote string
	ev     EditEvent
	perm   fs.FileMode

	remoteAt fileStamp // the remote file as it was downloaded or last uploaded
	localAt  fileStamp // the local file as it was last handled
	unsynced bool      // the last save could not be uploaded (conflict or error)
}

func (w *editWatch) send(state, msg string) {
	w.ev.State, w.ev.Message = state, msg
	w.h.emit("sftp:edit", w.ev)
}

func (w *editWatch) run() {
	defer func() {
		w.h.mu.Lock()
		delete(w.h.edits, w.ev.ID)
		w.h.mu.Unlock()
		if !w.unsynced { // a copy that could not be sent stays: it holds the user's work
			_ = os.RemoveAll(w.dir) // an editor that still holds the file keeps it: not an error
		}
	}()
	w.send("watching", "")

	t := time.NewTicker(editPoll)
	defer t.Stop()
	var pending *fileStamp // a change seen on the previous tick; uploaded when it stopped changing
	for {
		select {
		case <-w.ctx.Done():
			if w.changed() { // the last save may not have been picked up yet
				w.upload(context.Background())
			}
			msg := ""
			if w.unsynced {
				msg = w.local // where the unsent copy was left
			}
			w.send("stopped", msg)
			return
		case <-t.C:
		}
		st, err := os.Stat(w.local)
		if err != nil {
			continue // the editor replaces the file while saving
		}
		cur := fileStamp{st.ModTime(), st.Size()}
		if cur.equal(w.localAt) {
			pending = nil
			continue
		}
		if pending == nil || !pending.equal(cur) {
			pending = &cur // still being written: look again next tick
			continue
		}
		pending = nil
		w.upload(w.ctx)
	}
}

// changed reports whether the local file differs from what was last handled.
func (w *editWatch) changed() bool {
	st, err := os.Stat(w.local)
	return err == nil && !(fileStamp{st.ModTime(), st.Size()}).equal(w.localAt)
}

func (w *editWatch) upload(ctx context.Context) {
	st, err := os.Stat(w.local)
	if err != nil {
		return
	}
	w.localAt = fileStamp{st.ModTime(), st.Size()}
	// Never overwrite a file somebody else changed on the server in the meantime.
	if cur, err := w.c.sc.Stat(w.remote); err == nil && !(fileStamp{cur.ModTime(), cur.Size()}).equal(w.remoteAt) {
		w.unsynced = true
		w.send("conflict", i18n.T("sftp.edit_conflict", w.ev.Name))
		return
	}
	w.send("uploading", "")
	t := newTracker(nil, st.Size(), 0)
	if err := w.c.uploadFile(ctx, w.local, w.remote, w.perm, w.ev.Name, t); err != nil {
		w.unsynced = true
		w.send("error", err.Error())
		return
	}
	if cur, err := w.c.sc.Stat(w.remote); err == nil {
		w.remoteAt = fileStamp{cur.ModTime(), cur.Size()}
	}
	w.unsynced = false
	w.send("uploaded", "")
}
