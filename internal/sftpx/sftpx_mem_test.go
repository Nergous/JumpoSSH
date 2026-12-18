package sftpx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// memPut creates a remote file in the in-memory server.
func memPut(t *testing.T, c *Client, p, content string) {
	t.Helper()
	if err := c.sc.MkdirAll(pathDir(p)); err != nil {
		t.Fatal(err)
	}
	f, err := c.sc.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func pathDir(p string) string { return p[:strings.LastIndex(p, "/")] }

func TestMemListSymlinks(t *testing.T) {
	c := newMemClient(t)
	memPut(t, c, "/w/Alpha.txt", "hello")
	memPut(t, c, "/w/sub/x.txt", "x")
	if err := c.sc.Symlink("/w/sub", "/w/link-dir"); err != nil {
		t.Fatal(err)
	}
	if err := c.sc.Symlink("/w/Alpha.txt", "/w/link-file"); err != nil {
		t.Fatal(err)
	}
	if err := c.sc.Symlink("/w/missing", "/w/broken"); err != nil {
		t.Fatal(err)
	}
	got, err := c.List("/w")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	by := map[string]Entry{}
	for _, e := range got {
		names = append(names, e.Name)
		by[e.Name] = e
	}
	if want := "link-dir,sub,Alpha.txt,broken,link-file"; strings.Join(names, ",") != want {
		t.Fatalf("order = %v, want %s", names, want)
	}
	if e := by["link-dir"]; !e.IsDir || !e.IsLink {
		t.Errorf("link-dir = %+v", e)
	}
	if e := by["link-file"]; e.IsDir || !e.IsLink || e.Size != 5 {
		t.Errorf("link-file = %+v", e)
	}
	if e := by["broken"]; e.IsDir || !e.IsLink {
		t.Errorf("broken = %+v", e)
	}
	if e, err := c.Stat("/w/link-dir"); err != nil || !e.IsLink || !e.IsDir || e.Name != "link-dir" {
		t.Errorf("Stat(link-dir) = %+v, %v", e, err)
	}
	if ok, err := c.Exists("/w/broken"); err != nil || !ok {
		t.Errorf("Exists(broken) = %v, %v", ok, err)
	}
}

func TestMemRemoveDoesNotFollowSymlinks(t *testing.T) {
	c := newMemClient(t)
	memPut(t, c, "/keep/keep.txt", "keep")
	memPut(t, c, "/tree/a/b/c.txt", "c")
	memPut(t, c, "/tree/top.txt", "t")
	if err := c.sc.Symlink("/keep", "/tree/a/link-out"); err != nil {
		t.Fatal(err)
	}
	if err := c.sc.Symlink("/tree", "/tree/loop"); err != nil {
		t.Fatal(err)
	}
	if err := c.Remove("/tree"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.Exists("/tree"); ok {
		t.Error("tree still exists")
	}
	if ok, _ := c.Exists("/keep/keep.txt"); !ok {
		t.Error("symlink target was removed")
	}
}

func TestMemDownloadSymlinks(t *testing.T) {
	c := newMemClient(t)
	back := t.TempDir()
	memPut(t, c, "/tree/f.txt", "file")
	memPut(t, c, "/tree/sub/g.txt", "gg")
	if err := c.sc.Symlink("/tree/f.txt", "/tree/lf"); err != nil {
		t.Fatal(err)
	}
	if err := c.sc.Symlink("/tree", "/tree/loop"); err != nil {
		t.Fatal(err)
	}
	if err := c.sc.Symlink("/tree/nope", "/tree/broken"); err != nil {
		t.Fatal(err)
	}
	var rec recorder
	dst := filepath.Join(back, "out")
	if err := c.Download(context.Background(), "/tree", dst, rec.fn); err != nil {
		t.Fatal(err)
	}
	rec.check(t, 4+4+2, 3)
	if last := rec.calls[len(rec.calls)-1]; last.Skipped != 2 {
		t.Errorf("Skipped = %d, want 2", last.Skipped)
	}
	if b, err := os.ReadFile(filepath.Join(dst, "lf")); err != nil || string(b) != "file" {
		t.Errorf("symlink to file: %v %q", err, b)
	}
	for _, n := range []string{"loop", "broken"} {
		if _, err := os.Lstat(filepath.Join(dst, n)); err == nil {
			t.Errorf("%s must not be downloaded", n)
		}
	}
	noPartFiles(t, back)

}

// fakeFS is a canned remote tree: dir path -> entries.
type fakeFS map[string][]os.FileInfo

type fakeInfo struct {
	name string
	mode os.FileMode
	size int64
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return f.size }
func (f fakeInfo) Mode() os.FileMode  { return f.mode }
func (f fakeInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (f fakeInfo) IsDir() bool        { return f.mode.IsDir() }
func (f fakeInfo) Sys() any           { return nil }

func (f fakeFS) ReadDirContext(_ context.Context, p string) ([]os.FileInfo, error) {
	return f[p], nil
}
func (f fakeFS) Stat(p string) (os.FileInfo, error) { return nil, os.ErrNotExist }

func TestPlanDownloadRejectsHostileNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", `..\..\evil.txt`, `a\b`, "a/b", "../x", "x\x00y"} {
		fsys := fakeFS{"/tree": {
			fakeInfo{name: "good.txt", mode: 0o644, size: 1},
			fakeInfo{name: name, mode: 0o644, size: 1},
		}}
		if _, err := planDownload(context.Background(), fsys, "/tree"); err == nil {
			t.Errorf("name %q was accepted", name)
		}
	}
	// hostile name in a nested directory
	fsys := fakeFS{
		"/tree":     {fakeInfo{name: "sub", mode: os.ModeDir | 0o755}},
		"/tree/sub": {fakeInfo{name: `..\x`, mode: 0o644}},
	}
	if _, err := planDownload(context.Background(), fsys, "/tree"); err == nil {
		t.Error("nested hostile name was accepted")
	}
	// a clean tree is planned: sizes summed, special files and links skipped
	fsys = fakeFS{
		"/tree": {
			fakeInfo{name: "a.txt", mode: 0o644, size: 3},
			fakeInfo{name: "sub", mode: os.ModeDir | 0o755},
			fakeInfo{name: "sock", mode: os.ModeSocket | 0o644},
			fakeInfo{name: "lnk", mode: os.ModeSymlink | 0o777}, // Stat fails: broken
		},
		"/tree/sub": {fakeInfo{name: "b.txt", mode: 0o644, size: 4}},
	}
	pl, err := planDownload(context.Background(), fsys, "/tree")
	if err != nil {
		t.Fatal(err)
	}
	if pl.total != 7 || pl.skipped != 2 || len(pl.items) != 3 {
		t.Errorf("plan = total %d skipped %d items %d", pl.total, pl.skipped, len(pl.items))
	}
	for _, it := range pl.items {
		if it.rel == "" || strings.Contains(it.rel, "..") {
			t.Errorf("bad rel %q", it.rel)
		}
	}
}
func TestMemCancelDownload(t *testing.T) {
	c := newMemClient(t)
	back := t.TempDir()
	memPut(t, c, "/d/big.bin", strings.Repeat("0123456789abcdef", 1<<19)) // 8 MiB
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := c.Download(ctx, "/d/big.bin", filepath.Join(back, "big.bin"), func(p Progress) {
		if p.Done > 0 {
			cancel()
		}
	})
	if err == nil || ctx.Err() == nil {
		t.Fatalf("err = %v", err)
	}
	noPartFiles(t, back)
}
