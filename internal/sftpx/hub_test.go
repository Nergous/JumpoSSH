package sftpx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// hubEvents collects the events a Hub emits.
type hubEvents struct {
	mu       sync.Mutex
	progress []TransferEvent
	edits    []EditEvent
}

func (e *hubEvents) emit(name string, payload any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	switch v := payload.(type) {
	case TransferEvent:
		if name == "sftp:progress" {
			e.progress = append(e.progress, v)
		}
	case EditEvent:
		if name == "sftp:edit" {
			e.edits = append(e.edits, v)
		}
	}
}

// finalTransfer waits for the terminal event of a transfer.
func (e *hubEvents) finalTransfer(t *testing.T) TransferEvent {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		e.mu.Lock()
		n := len(e.progress)
		var l TransferEvent
		if n > 0 {
			l = e.progress[n-1]
		}
		e.mu.Unlock()
		if n > 0 && l.State != "running" {
			return l
		}
	}
	t.Fatal("transfer did not finish")
	return TransferEvent{}
}

// waitEdit waits until an edit event with the state appears and returns it.
func (e *hubEvents) waitEdit(t *testing.T, state string) EditEvent {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		e.mu.Lock()
		for _, ev := range e.edits {
			if ev.State == state {
				e.mu.Unlock()
				return ev
			}
		}
		e.mu.Unlock()
	}
	t.Fatalf("no edit event %q; got %+v", state, e.edits)
	return EditEvent{}
}

// testHub is a Hub whose session "s1" has a ready SFTP client (c may be nil: the work functions
// of the transfer tests never touch it).
func testHub(c *Client) (*Hub, *hubEvents) {
	ev := &hubEvents{}
	if c == nil {
		c = &Client{}
	}
	h := &Hub{Emit: ev.emit, clients: map[string]*Client{"s1": c}}
	return h, ev
}

func TestTransferEventsCarryKindAndPaths(t *testing.T) {
	h, ev := testHub(nil)
	paths := []string{filepath.Join("loc", "a.txt"), filepath.Join("loc", "b.txt"), filepath.Join("loc", "c.txt")}
	_, err := h.Start("s1", "upload", len(paths), func(i int) (string, string) { return "/srv/in", paths[i] },
		func(_ context.Context, _ *Client, i int, _ ProgressFunc) error {
			if i == 1 {
				return errors.New("permission denied")
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	last := ev.finalTransfer(t)
	if last.State != "error" || last.Kind != "upload" || last.Remote != "/srv/in" || last.Local != paths[1] || last.Session != "s1" {
		t.Errorf("%+v", last)
	}
	if !strings.Contains(last.Message, "b.txt") || !strings.Contains(last.Message, "permission denied") {
		t.Errorf("the failing item must be named: %q", last.Message)
	}
	ev.mu.Lock()
	defer ev.mu.Unlock()
	for _, e := range ev.progress {
		if e.Kind != "upload" || e.Remote != "/srv/in" || e.Local == "" {
			t.Errorf("event without kind/paths: %+v", e)
		}
	}
}

func TestTransferPanicBecomesErrorEvent(t *testing.T) {
	h, ev := testHub(nil)
	_, err := h.Start("s1", "download", 1, func(int) (string, string) { return "/r/f", "/l/f" },
		func(context.Context, *Client, int, ProgressFunc) error { panic("boom") })
	if err != nil {
		t.Fatal(err)
	}
	last := ev.finalTransfer(t)
	if last.State != "error" || !strings.Contains(last.Message, "boom") || last.Kind != "download" {
		t.Errorf("%+v", last)
	}
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if h.transferCount() == 0 {
			return
		}
	}
	t.Error("the transfer stayed registered after the panic")
}

// A copy abandoned after a cancellation may still report progress: nothing may follow the final
// event (and the shared event must not be written concurrently: run with -race).
func TestNoProgressAfterTheFinalEvent(t *testing.T) {
	h, ev := testHub(nil)
	late := make(chan struct{})
	started := make(chan struct{})
	id, err := h.Start("s1", "download", 1, func(int) (string, string) { return "/r/f", "/l/f" },
		func(ctx context.Context, _ *Client, _ int, prog ProgressFunc) error {
			go func() {
				<-late
				for i := 0; i < 50; i++ {
					prog(Progress{Name: "late", Done: int64(i)})
				}
			}()
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	h.Cancel(id)
	last := ev.finalTransfer(t)
	if last.State != "cancelled" {
		t.Fatalf("%+v", last)
	}
	ev.mu.Lock()
	n := len(ev.progress)
	ev.mu.Unlock()
	close(late)
	time.Sleep(100 * time.Millisecond)
	ev.mu.Lock()
	defer ev.mu.Unlock()
	if len(ev.progress) != n {
		t.Errorf("%d events arrived after the final one", len(ev.progress)-n)
	}
}

func TestTransfersWaitForASlot(t *testing.T) {
	h, ev := testHub(nil)
	h.MaxTransfers = 1
	release := make(chan struct{})
	var mu sync.Mutex
	running, maxRunning := 0, 0
	work := func(ctx context.Context, _ *Client, _ int, _ ProgressFunc) error {
		mu.Lock()
		running++
		if running > maxRunning {
			maxRunning = running
		}
		mu.Unlock()
		select {
		case <-release:
		case <-ctx.Done():
		}
		mu.Lock()
		running--
		mu.Unlock()
		return nil
	}
	item := func(int) (string, string) { return "/r", "/l" }
	for i := 0; i < 3; i++ {
		if _, err := h.Start("s1", "download", 1, item, work); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	if running != 1 {
		t.Errorf("running = %d, want 1 while the others wait", running)
	}
	mu.Unlock()
	close(release)
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		done := 0
		ev.mu.Lock()
		for _, e := range ev.progress {
			if e.State == "done" {
				done++
			}
		}
		ev.mu.Unlock()
		if done == 3 {
			break
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if maxRunning != 1 {
		t.Errorf("max concurrent = %d, want 1", maxRunning)
	}
}

func TestCancelWhileWaitingForASlot(t *testing.T) {
	h, ev := testHub(nil)
	h.MaxTransfers = 1
	block := make(chan struct{})
	defer close(block)
	item := func(int) (string, string) { return "/r", "/l" }
	holding := make(chan struct{})
	if _, err := h.Start("s1", "download", 1, item, func(ctx context.Context, _ *Client, _ int, _ ProgressFunc) error {
		close(holding)
		<-block
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-holding
	id, err := h.Start("s1", "download", 1, item, func(context.Context, *Client, int, ProgressFunc) error {
		t.Error("a cancelled transfer must not run")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	h.Cancel(id)
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		ev.mu.Lock()
		for _, e := range ev.progress {
			if e.ID == id && e.State == "cancelled" {
				ev.mu.Unlock()
				return
			}
		}
		ev.mu.Unlock()
	}
	t.Error("the waiting transfer was not cancelled")
}

func TestBlockedForEdit(t *testing.T) {
	for _, n := range []string{"a.exe", "A.BAT", "x.ps1", "s.js", "l.lnk", "p.jar"} {
		if !blockedForEdit(n, true) {
			t.Errorf("%s must be blocked on Windows", n)
		}
	}
	for _, n := range []string{"a.txt", "conf.yaml", "script.sh", "Makefile", "x.go"} {
		if blockedForEdit(n, true) {
			t.Errorf("%s must be allowed on Windows", n)
		}
	}
	if !blockedForEdit("x.desktop", false) || blockedForEdit("run.sh", false) || blockedForEdit("a.exe", false) {
		t.Error("the non-Windows list is wrong")
	}
}

// editTestHub gives a Hub on a real SFTP server plus a recorder of what would be opened.
func editTestHub(t *testing.T) (*Hub, *hubEvents, *[]string) {
	t.Helper()
	old, oldPoll := openFile, editPoll
	opened := &[]string{}
	var mu sync.Mutex
	openFile = func(p string) error {
		mu.Lock()
		*opened = append(*opened, p)
		mu.Unlock()
		return nil
	}
	editPoll = 20 * time.Millisecond
	t.Cleanup(func() { openFile, editPoll = old, oldPoll })
	h, ev := testHub(newTestClient(t))
	return h, ev, opened
}

// touch writes data and moves the modification time forward (some file systems have a coarse clock).
func touch(t *testing.T, p string, data []byte) {
	t.Helper()
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(p, future, future); err != nil {
		t.Fatal(err)
	}
}

func TestEditRemoteUploadsEverySave(t *testing.T) {
	h, ev, opened := editTestHub(t)
	remote := filepath.Join(t.TempDir(), "notes.txt")
	writeFile(t, remote, []byte("old"), 0o640)

	id, err := h.EditRemote("s1", rp(remote))
	if err != nil {
		t.Fatal(err)
	}
	if len(*opened) != 1 || filepath.Base((*opened)[0]) != "notes.txt" {
		t.Fatalf("opened %v", *opened)
	}
	local := (*opened)[0]
	if b, _ := os.ReadFile(local); string(b) != "old" {
		t.Fatalf("local copy = %q", b)
	}
	ev.waitEdit(t, "watching")

	touch(t, local, []byte("new text"))
	ev.waitEdit(t, "uploaded")
	if b, _ := os.ReadFile(remote); string(b) != "new text" {
		t.Errorf("remote = %q", b)
	}
	if !isWindows {
		if st, _ := os.Stat(remote); st.Mode().Perm() != 0o640 {
			t.Errorf("the permissions changed: %v", st.Mode().Perm())
		}
	}
	noPartFiles(t, filepath.Dir(remote))

	h.StopEdit(id)
	ev.waitEdit(t, "stopped")
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(filepath.Dir(local)); os.IsNotExist(err) {
			return
		}
	}
	t.Error("the temporary folder was not removed")
}

func TestEditRemoteDoesNotOverwriteAChangedServerFile(t *testing.T) {
	h, ev, opened := editTestHub(t)
	remote := filepath.Join(t.TempDir(), "conf.ini")
	writeFile(t, remote, []byte("v1"), 0o644)
	id, err := h.EditRemote("s1", rp(remote))
	if err != nil {
		t.Fatal(err)
	}
	local := (*opened)[0]
	ev.waitEdit(t, "watching")

	touch(t, remote, []byte("changed on the server"))
	touch(t, local, []byte("my edit"))
	ev.waitEdit(t, "conflict")
	if b, _ := os.ReadFile(remote); string(b) != "changed on the server" {
		t.Errorf("the server file was overwritten: %q", b)
	}
	h.StopEdit(id)
	stopped := ev.waitEdit(t, "stopped")
	if stopped.Message != local {
		t.Errorf("the unsent copy must be reported, got %q", stopped.Message)
	}
	if b, err := os.ReadFile(local); err != nil || string(b) != "my edit" {
		t.Errorf("the unsent copy was lost: %v %q", err, b)
	}
	_ = os.RemoveAll(filepath.Dir(local))
}

func TestEditRemoteRefusals(t *testing.T) {
	h, _, opened := editTestHub(t)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "evil.exe"), []byte("x"), 0o755)
	writeFile(t, filepath.Join(root, "ok.txt"), []byte("x"), 0o644)
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if isWindows {
		if _, err := h.EditRemote("s1", rp(filepath.Join(root, "evil.exe"))); err == nil {
			t.Error("an executable must not be opened")
		}
	}
	if _, err := h.EditRemote("s1", rp(filepath.Join(root, "dir"))); err == nil {
		t.Error("a directory must not be opened")
	}
	if _, err := h.EditRemote("s1", rp(filepath.Join(root, "missing.txt"))); err == nil {
		t.Error("a missing file must be an error")
	}
	if len(*opened) != 0 {
		t.Errorf("nothing may be opened, got %v", *opened)
	}
}

func TestEditRemoteUsesTheChosenEditor(t *testing.T) {
	h, ev, opened := editTestHub(t)
	var got [2]string
	old := openWith
	openWith = func(editor, p string) error { got = [2]string{editor, p}; return nil }
	t.Cleanup(func() { openWith = old })
	h.Editor = func() string { return "my-editor" }

	root := t.TempDir()
	// A type the system would run is fine here: the program receives it as a plain argument.
	writeFile(t, filepath.Join(root, "deploy.ps1"), []byte("x"), 0o644)
	id, err := h.EditRemote("s1", rp(filepath.Join(root, "deploy.ps1")))
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "my-editor" || filepath.Base(got[1]) != "deploy.ps1" {
		t.Errorf("editor call = %v", got)
	}
	if len(*opened) != 0 {
		t.Errorf("the system opener must not be used, got %v", *opened)
	}
	ev.waitEdit(t, "watching")
	h.StopEdit(id)
	ev.waitEdit(t, "stopped")
	_ = os.RemoveAll(filepath.Dir(got[1]))
}

func TestEditRemoteReportsAMissingEditor(t *testing.T) {
	h, _, opened := editTestHub(t)
	h.Editor = func() string { return filepath.Join(t.TempDir(), "no-such-editor") }
	remote := filepath.Join(t.TempDir(), "a.txt")
	writeFile(t, remote, []byte("a"), 0o644)
	if _, err := h.EditRemote("s1", rp(remote)); err == nil {
		t.Fatal("a missing editor must be an error")
	}
	if len(*opened) != 0 {
		t.Errorf("falling back to the system opener would hide the problem, got %v", *opened)
	}
}

func TestDropStopsEdits(t *testing.T) {
	h, ev, opened := editTestHub(t)
	remote := filepath.Join(t.TempDir(), "a.txt")
	writeFile(t, remote, []byte("a"), 0o644)
	if _, err := h.EditRemote("s1", rp(remote)); err != nil {
		t.Fatal(err)
	}
	ev.waitEdit(t, "watching")
	h.Drop("s1")
	ev.waitEdit(t, "stopped")
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		h.mu.Lock()
		n := len(h.edits)
		h.mu.Unlock()
		if n == 0 {
			_ = os.RemoveAll(filepath.Dir((*opened)[0]))
			return
		}
	}
	t.Error("the edit stayed registered")
}
