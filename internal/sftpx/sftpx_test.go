package sftpx

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// --- in-process SSH server that serves the "sftp" subsystem on 127.0.0.1 ----

const (
	testUser = "tester"
	testPass = "secret"
)

func startSFTPServer(t *testing.T, serve func(ch ssh.Channel)) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			if c.User() == testUser && string(p) == testPass {
				return nil, nil
			}
			return nil, errors.New("denied")
		},
	}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go serveConn(nc, cfg, serve)
		}
	}()
	return ln.Addr().String()
}

func serveConn(nc net.Conn, cfg *ssh.ServerConfig, serve func(ch ssh.Channel)) {
	sc, chans, reqs, err := ssh.NewServerConn(nc, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	go ssh.DiscardRequests(reqs)
	for newCh := range chans {
		if newCh.ChannelType() != "session" {
			newCh.Reject(ssh.UnknownChannelType, "only sessions")
			continue
		}
		ch, creqs, err := newCh.Accept()
		if err != nil {
			continue
		}
		go func() {
			for r := range creqs {
				ok := r.Type == "subsystem" && len(r.Payload) >= 4 && string(r.Payload[4:]) == "sftp"
				if r.WantReply {
					r.Reply(ok, nil)
				}
				if ok {
					go func() { serve(ch); ch.Close() }()

				}
			}
		}()
	}
}

// serveFS serves the real file system (every test path lives under t.TempDir()).
func serveFS(ch ssh.Channel) {
	if srv, err := sftp.NewServer(ch); err == nil {
		srv.Serve()
	}
}

// serveMem serves a private in-memory file system (symlinks and hostile names
// can be created in it on every OS).
func serveMem(ch ssh.Channel) {
	sftp.NewRequestServer(ch, sftp.InMemHandler()).Serve()
}

// newTestClient connects an sftpx.Client to a fresh in-process server on the real FS.
func newTestClient(t *testing.T) *Client { return connect(t, serveFS) }

// newMemClient connects to a fresh in-memory server; populate it through c.sc.
func newMemClient(t *testing.T) *Client { return connect(t, serveMem) }

func connect(t *testing.T, serve func(ch ssh.Channel)) *Client {
	t.Helper()
	addr := startSFTPServer(t, serve)
	sshc, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{
		User:            testUser,
		Auth:            []ssh.AuthMethod{ssh.Password(testPass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // tests only, loopback server
		Timeout:         10 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sshc.Close() })
	c, err := New(sshc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// rp turns a local path (always inside t.TempDir()) into the remote path the
// pkg/sftp server understands ("/C:/dir" on Windows).
func rp(p string) string {
	s := filepath.ToSlash(p)
	if runtime.GOOS == "windows" {
		return "/" + s
	}
	return s
}

func writeFile(t *testing.T, p string, data []byte, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, perm); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		t.Fatal(err)
	}
}

func randBytes(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		t.Fatal(err)
	}
	return b
}

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func noPartFiles(t *testing.T, root string) {
	t.Helper()
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, partSuffix) {
			t.Errorf("leftover %s", p)
		}
		return nil
	})
}

// recorder collects Progress calls.
type recorder struct {
	mu    sync.Mutex
	calls []Progress
}

func (r *recorder) fn(p Progress) {
	r.mu.Lock()
	r.calls = append(r.calls, p)
	r.mu.Unlock()
}

func (r *recorder) check(t *testing.T, wantTotal int64, wantFiles int) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.calls) == 0 {
		t.Fatal("no progress calls")
	}
	var prev int64
	for i, p := range r.calls {
		if p.Done < prev {
			t.Fatalf("call %d: Done went back %d -> %d", i, prev, p.Done)
		}
		prev = p.Done
	}
	last := r.calls[len(r.calls)-1]
	if last.Done != last.Total || last.Total != wantTotal {
		t.Fatalf("final progress = %+v, want Done==Total==%d", last, wantTotal)
	}
	if last.Files != wantFiles {
		t.Fatalf("final Files = %d, want %d", last.Files, wantFiles)
	}
}

// --- tests -------------------------------------------------------------------

func TestHome(t *testing.T) {
	c := newTestClient(t)
	h, err := c.Home()
	if err != nil || h == "" || !strings.Contains(h, "/") {
		t.Fatalf("Home = %q, %v", h, err)
	}
}

func TestListOrderingAndLinks(t *testing.T) {
	c := newTestClient(t)
	root := t.TempDir()
	for _, d := range []string{"b-dir", "A-dir", "c-dir"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(root, "zeta.txt"), []byte("zz"), 0o644)
	writeFile(t, filepath.Join(root, "Alpha.txt"), []byte("hello"), 0o644)
	writeFile(t, filepath.Join(root, "beta.txt"), nil, 0o644)
	mustSymlink(t, filepath.Join(root, "b-dir"), filepath.Join(root, "link-dir"))
	mustSymlink(t, filepath.Join(root, "Alpha.txt"), filepath.Join(root, "link-file"))
	mustSymlink(t, filepath.Join(root, "missing-target"), filepath.Join(root, "broken"))

	got, err := c.List(rp(root))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range got {
		names = append(names, e.Name)
	}
	want := []string{"A-dir", "b-dir", "c-dir", "link-dir", "Alpha.txt", "beta.txt", "broken", "link-file", "zeta.txt"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", names, want)
	}
	by := map[string]Entry{}
	for _, e := range got {
		by[e.Name] = e
	}
	if e := by["b-dir"]; !e.IsDir || e.IsLink || e.Path != path.Join(rp(root), "b-dir") || !strings.HasPrefix(e.Mode, "d") {
		t.Errorf("b-dir = %+v", e)
	}
	if e := by["link-dir"]; !e.IsDir || !e.IsLink || !strings.HasPrefix(e.Mode, "l") {
		t.Errorf("link-dir = %+v", e)
	}
	if e := by["link-file"]; e.IsDir || !e.IsLink || e.Size != 5 {
		t.Errorf("link-file = %+v", e)
	}
	if e := by["broken"]; e.IsDir || !e.IsLink {
		t.Errorf("broken = %+v", e)
	}
	if e := by["Alpha.txt"]; e.IsDir || e.IsLink || e.Size != 5 || e.ModTime < time.Now().Add(-time.Hour).UnixMilli() {
		t.Errorf("Alpha.txt = %+v", e)
	}
	if _, err := c.List(rp(filepath.Join(root, "nope"))); err == nil {
		t.Error("List of missing dir must fail")
	}
}

func TestStatExistsMkdirRename(t *testing.T) {
	c := newTestClient(t)
	root := t.TempDir()
	dir := rp(filepath.Join(root, "d"))

	if ok, err := c.Exists(dir); err != nil || ok {
		t.Fatalf("Exists before = %v, %v", ok, err)
	}
	if err := c.Mkdir(dir); err != nil {
		t.Fatal(err)
	}
	if ok, err := c.Exists(dir); err != nil || !ok {
		t.Fatalf("Exists after = %v, %v", ok, err)
	}
	if err := c.Mkdir(dir); err == nil {
		t.Error("second Mkdir must fail")
	}
	if err := c.Mkdir(path.Join(dir, "x", "y")); err == nil {
		t.Error("Mkdir without parent must fail (no MkdirAll)")
	}
	e, err := c.Stat(dir)
	if err != nil || !e.IsDir || e.Name != "d" || e.Path != dir {
		t.Fatalf("Stat = %+v, %v", e, err)
	}
	if _, err := c.Stat(dir + "-none"); err == nil {
		t.Error("Stat of missing path must fail")
	}

	writeFile(t, filepath.Join(root, "d", "f.txt"), []byte("x"), 0o644)
	writeFile(t, filepath.Join(root, "other.txt"), []byte("y"), 0o644)
	if err := c.Rename(path.Join(dir, "f.txt"), path.Join(dir, "g.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "d", "g.txt")); err != nil {
		t.Fatal(err)
	}
	if err := c.Rename(path.Join(dir, "g.txt"), rp(filepath.Join(root, "other.txt"))); err == nil {
		t.Error("Rename onto an existing file must fail")
	}
	if err := c.Rename(dir, rp(filepath.Join(root, "d2"))); err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.Exists(dir); ok {
		t.Error("old dir still exists")
	}
}

func TestRemoveRecursiveDoesNotFollowSymlinks(t *testing.T) {
	c := newTestClient(t)
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "keep.txt"), []byte("keep"), 0o644)

	tree := filepath.Join(root, "tree")
	writeFile(t, filepath.Join(tree, "a", "b", "c.txt"), []byte("c"), 0o644)
	writeFile(t, filepath.Join(tree, "top.txt"), []byte("t"), 0o644)
	if err := os.MkdirAll(filepath.Join(tree, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustSymlink(t, outside, filepath.Join(tree, "a", "link-out"))
	mustSymlink(t, tree, filepath.Join(tree, "loop"))

	if err := c.Remove(rp(tree)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(tree); !os.IsNotExist(err) {
		t.Fatalf("tree still there: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(outside, "keep.txt")); err != nil || string(b) != "keep" {
		t.Fatalf("symlink target was touched: %v %q", err, b)
	}

	// a symlink given directly is removed itself
	mustSymlink(t, outside, filepath.Join(root, "lnk"))
	if err := c.Remove(rp(filepath.Join(root, "lnk"))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep.txt")); err != nil {
		t.Fatal("target of directly removed symlink was touched")
	}

	// a plain file
	writeFile(t, filepath.Join(root, "one.txt"), []byte("1"), 0o644)
	if err := c.Remove(rp(filepath.Join(root, "one.txt"))); err != nil {
		t.Fatal(err)
	}
	if err := c.Remove(rp(filepath.Join(root, "one.txt"))); err == nil {
		t.Error("removing a missing path must fail")
	}
	for _, bad := range []string{"", "/", ".", "..", "/a/.."} {
		if err := c.Remove(bad); err == nil {
			t.Errorf("Remove(%q) must be refused", bad)
		}
	}
}

func TestFileRoundTrip(t *testing.T) {
	c := newTestClient(t)
	remoteRoot := t.TempDir()
	localRoot := t.TempDir()
	data := randBytes(t, 700_000)
	src := filepath.Join(localRoot, "data.bin")
	writeFile(t, src, data, 0o755)

	var up recorder
	if err := c.Upload(context.Background(), src, rp(remoteRoot), up.fn); err != nil {
		t.Fatal(err)
	}
	up.check(t, int64(len(data)), 1)
	remoteFile := filepath.Join(remoteRoot, "data.bin")
	got, err := os.ReadFile(remoteFile)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("uploaded content mismatch: %v", err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(remoteFile); fi.Mode().Perm() != 0o755 {
			t.Errorf("uploaded perm = %v, want 0755", fi.Mode().Perm())
		}
	}
	noPartFiles(t, remoteRoot)

	// uploading again replaces the existing file
	data2 := randBytes(t, 1000)
	writeFile(t, src, data2, 0o600)
	if err := c.Upload(context.Background(), src, rp(remoteRoot), nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(remoteFile); !bytes.Equal(got, data2) {
		t.Fatal("existing remote file was not replaced")
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(remoteFile); fi.Mode().Perm() != 0o600 {
			t.Errorf("replaced perm = %v, want 0600", fi.Mode().Perm())
		}
	}

	// download to an exact path (parent created); the remote permission bits are kept (0600 here)
	var down recorder
	dst := filepath.Join(localRoot, "sub", "dir", "copy.bin")
	if err := c.Download(context.Background(), rp(remoteFile), dst, down.fn); err != nil {
		t.Fatal(err)
	}
	down.check(t, int64(len(data2)), 1)
	if got, _ := os.ReadFile(dst); !bytes.Equal(got, data2) {
		t.Fatal("downloaded content mismatch")
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(dst); fi.Mode().Perm() != 0o600 {
			t.Errorf("downloaded perm = %v, want 0600", fi.Mode().Perm())
		}
	}
	noPartFiles(t, localRoot)

	// download over an existing file replaces it
	writeFile(t, dst, []byte("old"), 0o644)
	if err := c.Download(context.Background(), rp(remoteFile), dst, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dst); !bytes.Equal(got, data2) {
		t.Fatal("existing local file was not replaced")
	}
}

func TestEmptyFileRoundTrip(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, localRoot := t.TempDir(), t.TempDir()
	src := filepath.Join(localRoot, "empty")
	writeFile(t, src, nil, 0o644)
	var rec recorder
	if err := c.Upload(context.Background(), src, rp(remoteRoot), rec.fn); err != nil {
		t.Fatal(err)
	}
	rec.check(t, 0, 1)
	var rec2 recorder
	dst := filepath.Join(localRoot, "empty.copy")
	if err := c.Download(context.Background(), rp(filepath.Join(remoteRoot, "empty")), dst, rec2.fn); err != nil {
		t.Fatal(err)
	}
	rec2.check(t, 0, 1)
	if fi, err := os.Stat(dst); err != nil || fi.Size() != 0 {
		t.Fatalf("empty copy: %v %v", fi, err)
	}
}

func buildTree(t *testing.T, root string) (total int64, files int) {
	t.Helper()
	spec := map[string]int{
		"top.txt":              10,
		"big.bin":              200_000,
		"a/one.txt":            1,
		"a/b/two.txt":          70_000,
		"a/b/c/three.txt":      5,
		"Ünï/кириллица файл.t": 33,
	}
	for rel, n := range spec {
		perm := os.FileMode(0o644)
		if rel == "a/b/two.txt" {
			perm = 0o700
		}
		writeFile(t, filepath.Join(root, filepath.FromSlash(rel)), randBytes(t, n), perm)
		total += int64(n)
		files++
	}
	if err := os.MkdirAll(filepath.Join(root, "empty", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	return
}

func compareTrees(t *testing.T, a, b string) {
	t.Helper()
	count := 0
	err := filepath.WalkDir(a, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(a, p)
		q := filepath.Join(b, rel)
		ai, _ := os.Lstat(p)
		bi, err := os.Lstat(q)
		if err != nil {
			t.Errorf("missing %s: %v", q, err)
			return nil
		}
		if ai.IsDir() != bi.IsDir() {
			t.Errorf("%s: dir mismatch", rel)
			return nil
		}
		if ai.IsDir() {
			return nil
		}
		count++
		x, _ := os.ReadFile(p)
		y, _ := os.ReadFile(q)
		if !bytes.Equal(x, y) {
			t.Errorf("%s: content mismatch", rel)
		}
		if runtime.GOOS != "windows" && ai.Mode().Perm() != bi.Mode().Perm() {
			t.Errorf("%s: perm %v != %v", rel, ai.Mode().Perm(), bi.Mode().Perm())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("compared nothing")
	}
}

func TestDirectoryRoundTrip(t *testing.T) {
	c := newTestClient(t)
	localRoot := t.TempDir()
	remoteRoot := t.TempDir()
	back := t.TempDir()

	srcDir := filepath.Join(localRoot, "project")
	total, files := buildTree(t, srcDir)

	var up recorder
	if err := c.Upload(context.Background(), srcDir, rp(remoteRoot), up.fn); err != nil {
		t.Fatal(err)
	}
	up.check(t, total, files)
	remoteDir := filepath.Join(remoteRoot, "project")
	compareTrees(t, srcDir, remoteDir)
	noPartFiles(t, remoteRoot)

	var down recorder
	dst := filepath.Join(back, "restored")
	if err := c.Download(context.Background(), rp(remoteDir), dst, down.fn); err != nil {
		t.Fatal(err)
	}
	down.check(t, total, files)
	// downloaded files keep the remote permission bits
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(dst, "a", "b", "two.txt")); fi.Mode().Perm() != 0o700 {
			t.Errorf("downloaded perm = %v, want 0700", fi.Mode().Perm())
		}
		if fi, _ := os.Stat(filepath.Join(dst, "top.txt")); fi.Mode().Perm() != 0o644 {
			t.Errorf("downloaded perm = %v, want 0644", fi.Mode().Perm())
		}
		if fi, _ := os.Stat(filepath.Join(dst, "a")); fi.Mode().Perm() != 0o755 {
			t.Errorf("downloaded dir perm = %v, want 0755", fi.Mode().Perm())
		}
	}
	filepath.WalkDir(dst, func(p string, d os.DirEntry, err error) error {
		return nil
	})
	// the download has the same files
	for _, rel := range []string{"top.txt", "big.bin", "a/one.txt", "a/b/two.txt", "a/b/c/three.txt", "Ünï/кириллица файл.t"} {
		x, _ := os.ReadFile(filepath.Join(srcDir, filepath.FromSlash(rel)))
		y, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(x, y) {
			t.Errorf("%s: mismatch after download (%v)", rel, err)
		}
	}
	if fi, err := os.Stat(filepath.Join(dst, "empty", "nested")); err != nil || !fi.IsDir() {
		t.Errorf("empty nested dir not recreated: %v", err)
	}
	noPartFiles(t, back)

	// merging into an existing remote directory works
	if err := c.Upload(context.Background(), srcDir, rp(remoteRoot), nil); err != nil {
		t.Fatalf("second upload into existing dir: %v", err)
	}
}

func TestUploadSkipsNonRegular(t *testing.T) {
	c := newTestClient(t)
	localRoot, remoteRoot := t.TempDir(), t.TempDir()
	src := filepath.Join(localRoot, "tree")
	writeFile(t, filepath.Join(src, "real.txt"), []byte("real"), 0o644)
	other := t.TempDir()
	writeFile(t, filepath.Join(other, "x.txt"), []byte("x"), 0o644)
	mustSymlink(t, filepath.Join(src, "real.txt"), filepath.Join(src, "link-to-file"))
	mustSymlink(t, other, filepath.Join(src, "link-to-dir"))
	mustSymlink(t, filepath.Join(src, "nope"), filepath.Join(src, "broken"))

	var rec recorder
	if err := c.Upload(context.Background(), src, rp(remoteRoot), rec.fn); err != nil {
		t.Fatal(err)
	}
	rec.check(t, 8, 2) // real.txt + link-to-file (followed)
	if last := rec.calls[len(rec.calls)-1]; last.Skipped != 2 {
		t.Errorf("Skipped = %d, want 2", last.Skipped)
	}
	rd := filepath.Join(remoteRoot, "tree")
	if b, err := os.ReadFile(filepath.Join(rd, "link-to-file")); err != nil || string(b) != "real" {
		t.Errorf("link-to-file should be uploaded as a regular file: %v %q", err, b)
	}
	if fi, err := os.Lstat(filepath.Join(rd, "link-to-dir")); err == nil {
		t.Errorf("symlinked dir must not be uploaded: %v", fi.Mode())
	}
}

func TestDownloadSkipsSymlinkedDirs(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, back := t.TempDir(), t.TempDir()
	tree := filepath.Join(remoteRoot, "tree")
	writeFile(t, filepath.Join(tree, "f.txt"), []byte("file"), 0o644)
	mustSymlink(t, filepath.Join(tree, "f.txt"), filepath.Join(tree, "lf"))
	mustSymlink(t, tree, filepath.Join(tree, "loop"))
	mustSymlink(t, filepath.Join(tree, "nope"), filepath.Join(tree, "broken"))

	var rec recorder
	dst := filepath.Join(back, "out")
	if err := c.Download(context.Background(), rp(tree), dst, rec.fn); err != nil {
		t.Fatal(err)
	}
	rec.check(t, 8, 2)
	if last := rec.calls[len(rec.calls)-1]; last.Skipped != 2 {
		t.Errorf("Skipped = %d, want 2", last.Skipped)
	}
	if b, err := os.ReadFile(filepath.Join(dst, "lf")); err != nil || string(b) != "file" {
		t.Errorf("symlink to file should be downloaded as file: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dst, "loop")); err == nil {
		t.Error("symlinked dir must not be downloaded")
	}
}

func TestCancelDownloadLeavesNoPart(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, back := t.TempDir(), t.TempDir()
	big := randBytes(t, 8<<20)
	writeFile(t, filepath.Join(remoteRoot, "big.bin"), big, 0o644)
	writeFile(t, filepath.Join(remoteRoot, "dir", "big2.bin"), big, 0o644)

	for _, tc := range []struct{ name, remote, local string }{
		{"file", rp(filepath.Join(remoteRoot, "big.bin")), filepath.Join(back, "big.bin")},
		{"dir", rp(filepath.Join(remoteRoot, "dir")), filepath.Join(back, "dir")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var last Progress
			err := c.Download(ctx, tc.remote, tc.local, func(p Progress) {
				last = p
				if p.Done > 0 {
					cancel()
				}
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
			if last.Done >= last.Total {
				t.Fatalf("transfer was not interrupted: %+v", last)
			}
			noPartFiles(t, back)
			if tc.name == "file" {
				if _, err := os.Stat(tc.local); !os.IsNotExist(err) {
					t.Errorf("target must not exist after cancel: %v", err)
				}
			}
		})
	}
}

func TestCancelUploadLeavesNoPart(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, localRoot := t.TempDir(), t.TempDir()
	big := randBytes(t, 8<<20)
	src := filepath.Join(localRoot, "big.bin")
	writeFile(t, src, big, 0o644)
	writeFile(t, filepath.Join(localRoot, "dir", "big2.bin"), big, 0o644)

	for _, local := range []string{src, filepath.Join(localRoot, "dir")} {
		t.Run(filepath.Base(local), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var last Progress
			err := c.Upload(ctx, local, rp(remoteRoot), func(p Progress) {
				last = p
				if p.Done > 0 {
					cancel()
				}
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want context.Canceled", err)
			}
			if last.Done >= last.Total {
				t.Fatalf("transfer was not interrupted: %+v", last)
			}
			noPartFiles(t, remoteRoot)
			if _, err := os.Stat(filepath.Join(remoteRoot, "big.bin")); !os.IsNotExist(err) {
				t.Errorf("target must not exist after cancel: %v", err)
			}
		})
	}
}

func TestCancelledContextUpFront(t *testing.T) {
	c := newTestClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := t.TempDir()
	if err := c.Download(ctx, rp(root), filepath.Join(root, "x"), nil); !errors.Is(err, context.Canceled) {
		t.Errorf("Download err = %v", err)
	}
	if err := c.Upload(ctx, root, rp(root), nil); !errors.Is(err, context.Canceled) {
		t.Errorf("Upload err = %v", err)
	}
}

func TestUploadErrors(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, localRoot := t.TempDir(), t.TempDir()
	src := filepath.Join(localRoot, "f.txt")
	writeFile(t, src, []byte("data"), 0o644)

	if err := c.Upload(context.Background(), filepath.Join(localRoot, "missing"), rp(remoteRoot), nil); err == nil {
		t.Error("missing local source must fail")
	}
	if err := c.Upload(context.Background(), src, rp(filepath.Join(remoteRoot, "no-such-dir")), nil); err == nil {
		t.Error("missing remote dir must fail")
	}
	// target name is an existing directory: error, nothing left behind
	if err := os.Mkdir(filepath.Join(remoteRoot, "f.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := c.Upload(context.Background(), src, rp(remoteRoot), nil); err == nil {
		t.Error("uploading a file over a remote directory must fail")
	}
	noPartFiles(t, remoteRoot)
	if err := c.Upload(context.Background(), filepath.VolumeName(localRoot)+string(filepath.Separator), rp(remoteRoot), nil); err == nil {
		t.Error("uploading a filesystem root must be refused")
	}
}

// A copy whose result was delivered counts as finished: otherwise the cleanup of a failed
// transfer moves to the background and the .part file outlives the call.
func TestRunInterruptibleIsFinishedWithItsResult(t *testing.T) {
	want := errors.New("copy failed")
	for i := range 20000 {
		fin, err := runInterruptible(context.Background(), func() error { return want }, func() {})
		if err != want {
			t.Fatalf("err = %v, want %v", err, want)
		}
		if !isClosed(fin) {
			t.Fatalf("run %d: the result arrived before the copy was marked as finished", i)
		}
	}
}

func TestDownloadErrors(t *testing.T) {
	c := newTestClient(t)
	remoteRoot, back := t.TempDir(), t.TempDir()
	if err := c.Download(context.Background(), rp(filepath.Join(remoteRoot, "missing")), filepath.Join(back, "x"), nil); err == nil {
		t.Error("missing remote source must fail")
	}
	// local target is an existing directory: rename fails, .part removed
	writeFile(t, filepath.Join(remoteRoot, "f.txt"), []byte("x"), 0o644)
	if err := os.Mkdir(filepath.Join(back, "f.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := c.Download(context.Background(), rp(filepath.Join(remoteRoot, "f.txt")), filepath.Join(back, "f.txt"), nil); err == nil {
		t.Error("downloading onto a local directory must fail")
	}
	noPartFiles(t, back)
}

func TestHostileRemoteNameRejectedBeforeWriting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a name with a backslash cannot be created on Windows; checkName is covered separately")
	}
	c := newTestClient(t)
	remoteRoot, back := t.TempDir(), t.TempDir()
	tree := filepath.Join(remoteRoot, "tree")
	writeFile(t, filepath.Join(tree, "aaa-good.txt"), []byte("ok"), 0o644)
	writeFile(t, filepath.Join(tree, `..\..\evil.txt`), []byte("bad"), 0o644)
	dst := filepath.Join(back, "out")
	if err := c.Download(context.Background(), rp(tree), dst, nil); err == nil {
		t.Fatal("hostile name must be rejected")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Errorf("nothing may be created before the plan is validated: %v", err)
	}
}

func TestCheckName(t *testing.T) {
	bad := []string{"", ".", "..", "a/b", "../x", `a\b`, `..\x`, "x\x00y"}
	for _, n := range bad {
		for _, win := range []bool{false, true} {
			if checkName(n, win) == nil {
				t.Errorf("checkName(%q, windows=%v) accepted", n, win)
			}
		}
	}
	winOnly := []string{"C:evil", "a:b", "CON", "nul.txt", "Com1.log", "LPT9", "trail.", "trail ", "q?", "a*b", "a|b", `a"b`, "<x>", "ctl\x01"}
	for _, n := range winOnly {
		if checkName(n, true) == nil {
			t.Errorf("checkName(%q, windows) accepted", n)
		}
		if strings.ContainsAny(n, "\x00") {
			continue
		}
		if err := checkName(n, false); err != nil {
			t.Errorf("checkName(%q, unix) = %v, want ok", n, err)
		}
	}
	good := []string{"file.txt", ".hidden", "a b", "Ünï", "кириллица", "...x", "CONSOLE", "x.CON", "a-b_c.tar.gz", "..."[:2] + "x"}
	for _, n := range good {
		for _, win := range []bool{false, true} {
			if err := checkName(n, win); err != nil {
				t.Errorf("checkName(%q, windows=%v) = %v", n, win, err)
			}
		}
	}
}

func TestWithin(t *testing.T) {
	root := t.TempDir()
	if !within(root, root) || !within(root, filepath.Join(root, "a", "b")) {
		t.Error("paths inside root rejected")
	}
	if within(root, filepath.Join(root, "..", "x")) || within(root, filepath.Dir(root)) {
		t.Error("paths outside root accepted")
	}
}

func TestLocalPerm(t *testing.T) {
	if runtime.GOOS == "windows" {
		if localPerm(0o600, false) != 0o644 || localPerm(0o600, true) != 0o755 {
			t.Error("windows defaults wrong")
		}
		return
	}
	if got := localPerm(os.ModeSetuid|0o755, false); got != 0o755 {
		t.Errorf("setuid copied: %v", got)
	}
	if got := localPerm(0o400, true); got != 0o700 {
		t.Errorf("dir perm = %v, want 0700", got)
	}
}

func TestConcurrentUse(t *testing.T) {
	c := newTestClient(t)
	root := t.TempDir()
	for i := 0; i < 5; i++ {
		writeFile(t, filepath.Join(root, "d", string(rune('a'+i))+".txt"), randBytes(t, 50_000), 0o644)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 32)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := c.List(rp(filepath.Join(root, "d"))); err != nil {
				errs <- err
			}
			dst := filepath.Join(t.TempDir(), "copy")
			if err := c.Download(context.Background(), rp(filepath.Join(root, "d")), dst, nil); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestProgressThrottled(t *testing.T) {
	var n int
	tr := newTracker(func(Progress) { n++ }, 1000, 0)
	for i := 0; i < 1000; i++ {
		tr.add(1)
	}
	if n < 1 || n > 3 {
		t.Errorf("a burst produced %d callbacks, want 1..3", n)
	}
	before := n
	tr.finish()
	if n != before+1 {
		t.Error("finish must always report")
	}
}
