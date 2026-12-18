package sftpx

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// --- an in-memory server whose handlers can be observed and sabotaged ------------

type cmdWrap struct {
	sftp.FileCmder
	fn func(*sftp.Request) error
}

func (c cmdWrap) Filecmd(r *sftp.Request) error {
	if err := c.fn(r); err != nil {
		return err
	}
	return c.FileCmder.Filecmd(r)
}

type putWrap struct {
	sftp.FileWriter
	wrap func(io.WriterAt) io.WriterAt
}

func (p putWrap) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	w, err := p.FileWriter.Filewrite(r)
	if err != nil {
		return nil, err
	}
	return p.wrap(w), nil
}

type getWrap struct {
	sftp.FileReader
	wrap func(io.ReaderAt) io.ReaderAt
}

func (g getWrap) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	rd, err := g.FileReader.Fileread(r)
	if err != nil {
		return nil, err
	}
	return g.wrap(rd), nil
}

type writerAtFunc func(p []byte, off int64) (int, error)

func (f writerAtFunc) WriteAt(p []byte, off int64) (int, error) { return f(p, off) }

type readerAtFunc func(p []byte, off int64) (int, error)

func (f readerAtFunc) ReadAt(p []byte, off int64) (int, error) { return f(p, off) }

func serveWrapped(wrap func(h *sftp.Handlers)) func(ssh.Channel) {
	return func(ch ssh.Channel) {
		h := sftp.InMemHandler()
		wrap(&h)
		sftp.NewRequestServer(ch, h).Serve()
	}
}

// events records what the server saw, in order.
type events struct {
	mu sync.Mutex
	l  []string
}

func (e *events) add(s string) {
	e.mu.Lock()
	e.l = append(e.l, s)
	e.mu.Unlock()
}

func (e *events) list() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.l...)
}

func (e *events) index(s string) int {
	for i, v := range e.list() {
		if v == s {
			return i
		}
	}
	return -1
}

// mustDirLink makes a directory link: a symlink, or a junction on Windows without the
// symlink privilege.
func mustDirLink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err == nil {
		return
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err == nil {
			return
		} else {
			t.Skipf("no directory links available: %v %s", err, out)
		}
	}
	t.Skip("no directory links available")
}

func memRead(t *testing.T, c *Client, p string) string {
	t.Helper()
	f, err := c.sc.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func memNames(t *testing.T, c *Client, dir string) []string {
	t.Helper()
	infos, err := c.sc.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, fi := range infos {
		out = append(out, fi.Name())
	}
	return out
}

// --- 1. permissions are set before any data is written -------------------------

func TestUploadChmodBeforeData(t *testing.T) {
	var ev events
	var failChmod atomic.Bool
	c := connect(t, serveWrapped(func(h *sftp.Handlers) {
		h.FileCmd = cmdWrap{h.FileCmd, func(r *sftp.Request) error {
			if r.Method == "Setstat" && r.AttrFlags().Permissions {
				ev.add("chmod")
				if failChmod.Load() {
					return errors.New("chmod refused")
				}
			}
			return nil
		}}
		h.FilePut = putWrap{h.FilePut, func(w io.WriterAt) io.WriterAt {
			return writerAtFunc(func(p []byte, off int64) (int, error) {
				ev.add("write")
				return w.WriteAt(p, off)
			})
		}}
	}))
	if err := c.sc.MkdirAll("/up"); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "secret.txt")
	writeFile(t, src, []byte("top secret"), 0o600)
	up := func(perm os.FileMode, dst string) error {
		return c.uploadFile(context.Background(), src, dst, perm, "secret.txt", newTracker(nil, 10, 0))
	}

	// chmod works: it precedes the first write
	if err := up(0o600, "/up/a"); err != nil {
		t.Fatal(err)
	}
	if memRead(t, c, "/up/a") != "top secret" {
		t.Error("content")
	}
	ci, wi := ev.index("chmod"), ev.index("write")
	if ci < 0 || wi < 0 || ci > wi {
		t.Errorf("chmod must come before the data: %v", ev.list())
	}

	// chmod refused and the mode is private: nothing is written, nothing is left
	failChmod.Store(true)
	before := len(ev.list())
	if err := up(0o600, "/up/b"); err == nil {
		t.Fatal("a private file was uploaded although chmod failed")
	}
	for _, e := range ev.list()[before:] {
		if e == "write" {
			t.Error("data was written into a file with unknown permissions")
		}
	}
	if got := memNames(t, c, "/up"); strings.Join(got, ",") != "a" {
		t.Errorf("leftovers after the refused upload: %v", got)
	}
	before = len(ev.list())

	// chmod refused but 0644 or looser: carry on
	for i, perm := range []os.FileMode{0o644, 0o755, 0o666} {
		if err := up(perm, "/up/c"+string(rune('0'+i))); err != nil {
			t.Errorf("perm %o: %v", perm, err)
		}
	}
	// but not for 0640 or 0600
	for i, perm := range []os.FileMode{0o640, 0o600, 0o400} {
		if err := up(perm, "/up/d"+string(rune('0'+i))); err == nil {
			t.Errorf("perm %o: upload went ahead without chmod", perm)
		}
	}
}

// --- 2. download name collisions and temporary names ---------------------------

func TestPlanDownloadNameCollision(t *testing.T) {
	for _, tc := range []struct{ a, b string }{{"File.txt", "file.txt"}, {"README", "readme"}, {"Dir", "dir"}} {
		fsys := fakeFS{"/t": {
			fakeInfo{name: tc.a, mode: 0o644, size: 1},
			fakeInfo{name: tc.b, mode: 0o644, size: 1},
		}}
		_, err := planDownload(context.Background(), fsys, "/t")
		if err == nil || !strings.Contains(err.Error(), tc.a) || !strings.Contains(err.Error(), tc.b) {
			t.Errorf("%s/%s: err = %v", tc.a, tc.b, err)
		}
	}
	// a file and a directory too, also below a subdirectory
	fsys := fakeFS{
		"/t":       {fakeInfo{name: "sub", mode: os.ModeDir | 0o755}},
		"/t/sub":   {fakeInfo{name: "A", mode: os.ModeDir | 0o755}, fakeInfo{name: "a", mode: 0o644}},
		"/t/sub/A": nil,
	}
	if _, err := planDownload(context.Background(), fsys, "/t"); err == nil {
		t.Error("file/dir collision accepted")
	}
	// the same name in different directories is fine
	fsys = fakeFS{
		"/t":   {fakeInfo{name: "x", mode: os.ModeDir | 0o755}, fakeInfo{name: "y", mode: os.ModeDir | 0o755}},
		"/t/x": {fakeInfo{name: "f", mode: 0o644}},
		"/t/y": {fakeInfo{name: "F", mode: 0o644}},
	}
	if _, err := planDownload(context.Background(), fsys, "/t"); err != nil {
		t.Errorf("different directories: %v", err)
	}
}

func TestDownloadPartNameNeverCollides(t *testing.T) {
	c := newMemClient(t)
	memPut(t, c, "/tree/x", "plain")
	memPut(t, c, "/tree/x.part", "looks like a temp file")
	back := t.TempDir()
	dst := filepath.Join(back, "out")
	if err := c.Download(context.Background(), "/tree", dst, nil); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"x": "plain", "x.part": "looks like a temp file"} {
		b, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil || string(b) != want {
			t.Errorf("%s = %q, %v", name, b, err)
		}
	}
	// single file: an unrelated local "x.part" is left alone
	keep := filepath.Join(back, "x.part")
	writeFile(t, keep, []byte("mine"), 0o644)
	if err := c.Download(context.Background(), "/tree/x", filepath.Join(back, "x"), nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(keep); string(b) != "mine" {
		t.Errorf("an existing x.part was overwritten: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(back, "x")); string(b) != "plain" {
		t.Errorf("x = %q", b)
	}
	entries, _ := os.ReadDir(back)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			t.Errorf("temporary file left behind: %s", e.Name())
		}
	}
}

// --- 3. symlinks in the download target ----------------------------------------

func TestCheckNoSymlinks(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "real", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustDirLink(t, other, filepath.Join(root, "link"))
	mustDirLink(t, filepath.Join(root, "real"), filepath.Join(root, "real2"))

	ok := []string{root, filepath.Join(root, "real"), filepath.Join(root, "real", "deep", "new", "er"), filepath.Join(root, "missing", "x")}
	for _, p := range ok {
		if err := checkNoSymlinks(root, p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	bad := []string{filepath.Join(root, "link"), filepath.Join(root, "link", "x"), filepath.Join(root, "real2", "deep")}
	for _, p := range bad {
		if err := checkNoSymlinks(root, p); err == nil {
			t.Errorf("%s accepted", p)
		}
	}
	if err := checkNoSymlinks(root, filepath.Join(root, "..", "x")); err == nil {
		t.Error("a path outside the root accepted")
	}
	// the root itself may be a symlink chosen by the user
	linkRoot := filepath.Join(t.TempDir(), "root-link")
	mustDirLink(t, root, linkRoot)
	if err := checkNoSymlinks(linkRoot, filepath.Join(linkRoot, "real")); err != nil {
		t.Errorf("symlinked root: %v", err)
	}
}

func TestDownloadRefusesSymlinkInTarget(t *testing.T) {
	c := newMemClient(t)
	memPut(t, c, "/tree/sub/f.txt", "payload")
	memPut(t, c, "/tree/top.txt", "t")
	back, outside := t.TempDir(), t.TempDir()
	dst := filepath.Join(back, "out")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	mustDirLink(t, outside, filepath.Join(dst, "sub"))

	err := c.Download(context.Background(), "/tree", dst, nil)
	if err == nil {
		t.Fatal("download through a symlink was accepted")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("data escaped through the symlink: %v", entries)
	}
}

// --- 4. permissions of downloaded files and directories ------------------------

func TestDownloadPerms(t *testing.T) {
	old := isWindows
	isWindows = false
	t.Cleanup(func() { isWindows = old })
	for _, tc := range []struct{ in, want os.FileMode }{
		{0o644, 0o644}, {0o755, 0o755}, {0o600, 0o600}, {0o400, 0o600}, {0o000, 0o600},
		{0o777, 0o777}, {os.ModeSetuid | 0o755, 0o755},
	} {
		if got := downloadFilePerm(tc.in); got != tc.want {
			t.Errorf("file %v -> %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want os.FileMode }{
		{os.ModeDir | 0o755, 0o755}, {os.ModeDir | 0o750, 0o755}, {os.ModeDir | 0o705, 0o755},
		{os.ModeDir | 0o700, 0o700}, {os.ModeDir | 0o500, 0o700},
	} {
		if got := downloadDirPerm(tc.in); got != tc.want {
			t.Errorf("dir %v -> %v, want %v", tc.in, got, tc.want)
		}
	}
	isWindows = true
	if downloadFilePerm(0o600) != 0o644 || downloadDirPerm(os.ModeDir|0o700) != 0o755 {
		t.Error("windows values")
	}
}

func TestDownloadAppliesRemotePerms(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not meaningful on Windows")
	}
	c := newTestClient(t)
	remote, back := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(remote, "tree", "private.key"), []byte("k"), 0o600)
	writeFile(t, filepath.Join(remote, "tree", "pub.txt"), []byte("p"), 0o644)
	writeFile(t, filepath.Join(remote, "tree", "run.sh"), []byte("#!"), 0o755)
	if err := os.Mkdir(filepath.Join(remote, "tree", "priv"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(remote, "tree", "priv", "f"), []byte("f"), 0o640)
	dst := filepath.Join(back, "out")
	if err := c.Download(context.Background(), rp(filepath.Join(remote, "tree")), dst, nil); err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]os.FileMode{
		"private.key": 0o600, "pub.txt": 0o644, "run.sh": 0o755, "priv": 0o700, "priv/f": 0o640,
	} {
		fi, err := os.Stat(filepath.Join(dst, filepath.FromSlash(rel)))
		if err != nil || fi.Mode().Perm() != want {
			t.Errorf("%s: %v %v, want %v", rel, fi, err, want)
		}
	}
}

// --- 5. cancelling a transfer that hangs ---------------------------------------

func TestCancelHungDownload(t *testing.T) {
	old := cancelGrace
	cancelGrace = 100 * time.Millisecond
	t.Cleanup(func() { cancelGrace = old })

	var hang atomic.Bool
	release := make(chan struct{})
	var once sync.Once
	free := func() { once.Do(func() { close(release) }) }
	t.Cleanup(free)
	c := connect(t, serveWrapped(func(h *sftp.Handlers) {
		h.FileGet = getWrap{h.FileGet, func(r io.ReaderAt) io.ReaderAt {
			return readerAtFunc(func(p []byte, off int64) (int, error) {
				if hang.Load() {
					<-release
				}
				return r.ReadAt(p, off)
			})
		}}
	}))
	memPut(t, c, "/d/big.bin", strings.Repeat("0123456789abcdef", 1<<14))
	hang.Store(true)
	back := t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(150*time.Millisecond, cancel)
	start := time.Now()
	err := c.Download(ctx, "/d/big.bin", filepath.Join(back, "big.bin"), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("cancel took %v", d)
	}
	noPartFiles(t, back)
	entries, _ := os.ReadDir(back)
	if len(entries) != 0 {
		t.Errorf("leftovers: %v", entries)
	}
	free()
}

func TestCancelHungUpload(t *testing.T) {
	old := cancelGrace
	cancelGrace = 100 * time.Millisecond
	t.Cleanup(func() { cancelGrace = old })

	var hang atomic.Bool
	release := make(chan struct{})
	var once sync.Once
	free := func() { once.Do(func() { close(release) }) }
	t.Cleanup(free)
	c := connect(t, serveWrapped(func(h *sftp.Handlers) {
		h.FilePut = putWrap{h.FilePut, func(w io.WriterAt) io.WriterAt {
			return writerAtFunc(func(p []byte, off int64) (int, error) {
				if hang.Load() {
					<-release
				}
				return w.WriteAt(p, off)
			})
		}}
	}))
	if err := c.sc.MkdirAll("/up"); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "big.bin")
	writeFile(t, src, bytes.Repeat([]byte("x"), 1<<20), 0o644)
	hang.Store(true)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(150*time.Millisecond, cancel)
	start := time.Now()
	err := c.Upload(ctx, src, "/up", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("cancel took %v", d)
	}
	free()
	// the part file is removed once the blocked copy lets go of it
	deadline := time.Now().Add(5 * time.Second)
	for {
		names := memNames(t, c, "/up")
		if len(names) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("leftovers on the server: %v", names)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// --- 6. uploaded folders do not follow links that leave them -------------------

func TestUploadSkipsSymlinkLeavingRoot(t *testing.T) {
	c := newTestClient(t)
	localRoot, remoteRoot, outside := t.TempDir(), t.TempDir(), t.TempDir()
	src := filepath.Join(localRoot, "tree")
	writeFile(t, filepath.Join(src, "real.txt"), []byte("real"), 0o644)
	writeFile(t, filepath.Join(src, "sub", "inner.txt"), []byte("in"), 0o644)
	writeFile(t, filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644)
	mustSymlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(src, "leak"))
	mustSymlink(t, filepath.Join(src, "sub", "inner.txt"), filepath.Join(src, "inside"))

	var rec recorder
	if err := c.Upload(context.Background(), src, rp(remoteRoot), rec.fn); err != nil {
		t.Fatal(err)
	}
	last := rec.calls[len(rec.calls)-1]
	if last.Skipped != 1 || last.Files != 3 {
		t.Errorf("progress = %+v, want Skipped 1 and 3 files", last)
	}
	rd := filepath.Join(remoteRoot, "tree")
	if _, err := os.Lstat(filepath.Join(rd, "leak")); err == nil {
		t.Error("a symlink leaving the folder was uploaded")
	}
	if b, err := os.ReadFile(filepath.Join(rd, "inside")); err != nil || string(b) != "in" {
		t.Errorf("a symlink inside the folder must still be followed: %v %q", err, b)
	}
}

// --- 7. replace without posix-rename -------------------------------------------

func TestReplaceWithoutPosixRename(t *testing.T) {
	c := newMemClient(t)
	c.noPosixRename = true
	memPut(t, c, "/r/dst", "old")
	memPut(t, c, "/r/new.part", "new")
	if err := c.replace("/r/new.part", "/r/dst"); err != nil {
		t.Fatal(err)
	}
	if memRead(t, c, "/r/dst") != "new" {
		t.Error("destination not replaced")
	}
	if got := memNames(t, c, "/r"); strings.Join(got, ",") != "dst" {
		t.Errorf("leftovers: %v", got)
	}

	// the second rename fails (no part file): the old file must be back
	if err := c.replace("/r/missing.part", "/r/dst"); err == nil {
		t.Fatal("expected an error")
	}
	if memRead(t, c, "/r/dst") != "new" {
		t.Error("the old destination was lost")
	}
	if got := memNames(t, c, "/r"); strings.Join(got, ",") != "dst" {
		t.Errorf("backup left behind: %v", got)
	}

	// a directory is never replaced
	if err := c.sc.MkdirAll("/r/adir"); err != nil {
		t.Fatal(err)
	}
	memPut(t, c, "/r/p.part", "x")
	if err := c.replace("/r/p.part", "/r/adir"); err == nil {
		t.Error("a directory was replaced")
	}
	// no existing destination
	if err := c.replace("/r/p.part", "/r/fresh"); err != nil || memRead(t, c, "/r/fresh") != "x" {
		t.Errorf("fresh destination: %v", err)
	}
}
