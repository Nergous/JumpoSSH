package sftpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/pkg/sftp"

	"jumpossh/internal/i18n"
)

const (
	partSuffix = ".part"
	posixRen   = "posix-rename@openssh.com"
)

var isWindows = runtime.GOOS == "windows"

// cancelGrace is how long a cancelled transfer waits for its blocked copy to notice
// before it gives up on it (the copy is then finished and cleaned up in the background).
var cancelGrace = time.Second

// item is one planned file or directory of a recursive transfer.
type item struct {
	rel  string // slash separated, relative to the transfer root ("" = the root itself)
	src  string // source path (remote for downloads, local for uploads)
	dir  bool
	size int64
	mode fs.FileMode // permission bits of the source: local (uploads) or remote (downloads)
}

type plan struct {
	items   []item
	total   int64
	skipped int
}

// checkName rejects remote entry names that could escape the target directory
// or are not valid on the local file system. windows selects the stricter
// Windows rules (backslash, colon, reserved device names, ...).
func checkName(name string, windows bool) error {
	switch name {
	case "", ".", "..":
		return fmt.Errorf("unsafe remote name %q", name)
	}
	if strings.ContainsAny(name, "/\\\x00") {
		return fmt.Errorf("unsafe remote name %q", name)
	}
	if !windows {
		return nil
	}
	if strings.ContainsAny(name, ":<>\"|?*") {
		return fmt.Errorf("remote name %q is not valid on Windows", name)
	}
	for _, r := range name {
		if r < 0x20 {
			return fmt.Errorf("remote name %q is not valid on Windows", name)
		}
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return fmt.Errorf("remote name %q is not valid on Windows", name)
	}
	base := name
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch strings.ToUpper(strings.TrimRight(base, " ")) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return fmt.Errorf("remote name %q is a reserved Windows device name", name)
	}
	return nil
}

// localPerm returns the permission bits used on the remote side for a local
// file or directory: the local bits (without setuid/setgid/sticky); 0644/0755 on
// Windows where the bits are not meaningful. Directories stay owner-writable.
func localPerm(m fs.FileMode, dir bool) fs.FileMode {
	if isWindows {
		if dir {
			return 0o755
		}
		return 0o644
	}
	p := m.Perm()
	if dir {
		p |= 0o700
	}
	return p
}

// ---------------------------------------------------------------- helpers

// onceCloser makes Close idempotent and safe to call from several goroutines (a cancelled
// transfer closes its handle from context.AfterFunc while the normal path may close it too).
type onceCloser struct {
	once sync.Once
	c    io.Closer
	err  error
}

func (o *onceCloser) Close() error {
	o.once.Do(func() { o.err = o.c.Close() })
	return o.err
}

// runInterruptible runs a blocking copy in its own goroutine. When ctx ends first it calls
// interrupt (which should close the local handle so a blocked local read or write fails),
// waits up to cancelGrace for the copy to return and then reports ctx.Err() either way.
// The returned channel is closed when the copy has really returned; a caller that finds
// it still open must not touch the handles the copy uses until it is.
func runInterruptible(ctx context.Context, fn func() error, interrupt func()) (<-chan struct{}, error) {
	res := make(chan error, 1)
	fin := make(chan struct{})
	go func() {
		res <- fn()
		close(fin)
	}()
	select {
	case err := <-res:
		return fin, err
	case <-ctx.Done():
	}
	interrupt()
	t := time.NewTimer(cancelGrace)
	defer t.Stop()
	select {
	case <-fin:
	case <-t.C:
	}
	return fin, ctx.Err()
}

func isClosed(ch <-chan struct{}) bool {
	if ch == nil {
		return true
	}
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// afterFinished runs f now when the copy behind fin is over, otherwise as soon as it is.
func afterFinished(fin <-chan struct{}, f func()) {
	if isClosed(fin) {
		f()
		return
	}
	go func() {
		<-fin
		f()
	}()
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// downloadFilePerm is the mode of a downloaded file: the remote permission bits without
// execute-for-nobody surprises (never setuid/setgid/sticky), at least owner read/write.
// On Windows the bits are meaningless and ignored.
func downloadFilePerm(m fs.FileMode) fs.FileMode {
	if isWindows {
		return 0o644
	}
	return (m.Perm() & 0o777) | 0o600
}

// downloadDirPerm is the mode of a created local directory: 0755, or 0700 when the remote
// directory grants nothing to group and others.
func downloadDirPerm(m fs.FileMode) fs.FileMode {
	if isWindows || m.Perm()&0o077 != 0 {
		return 0o755
	}
	return 0o700
}

// checkNoSymlinks makes sure no existing component of p below root is a symlink (or another
// reparse point such as a junction). root itself is the user's choice and may be one. A
// pre-existing link inside the target tree could otherwise redirect the downloaded data
// to any place the user can write to.
func checkNoSymlinks(root, p string) error {
	rel, err := filepath.Rel(root, p)
	if err != nil || !(rel == "." || filepath.IsLocal(rel)) {
		return errors.New(i18n.T("sftp.unsafe_target", p))
	}
	if rel == "." {
		return nil
	}
	cur := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // the rest does not exist yet and will be created as plain directories
			}
			return err
		}
		if fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return errors.New(i18n.T("sftp.symlink_in_target", cur))
		}
	}
	return nil
}

// truncRunes shortens s to at most n runes.
func truncRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

// ---------------------------------------------------------------- download

// remoteFS is the part of the SFTP client the download planner needs.
type remoteFS interface {
	ReadDirContext(ctx context.Context, p string) ([]os.FileInfo, error)
	Stat(p string) (os.FileInfo, error)
}

// planDownload walks the remote tree below root. Names are validated, symlinked
// directories and non-regular entries are not followed (counted as skipped). Two
// entries whose local names differ only in case are refused: on a case-insensitive
// file system (Windows, macOS) one would silently overwrite the other.
func planDownload(ctx context.Context, rfs remoteFS, root string) (*plan, error) {
	p := &plan{}
	seen := map[string]string{} // lower-cased relative path -> the name as sent by the server
	var walk func(dir, rel string) error
	walk = func(dir, rel string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		infos, err := rfs.ReadDirContext(ctx, dir)
		if err != nil {
			return fmt.Errorf("sftp list %s: %w", dir, err)
		}
		for _, fi := range infos {
			name := fi.Name()
			if err := checkName(name, isWindows); err != nil {
				return fmt.Errorf("sftp download %s: %w", dir, err)
			}
			rp := path.Join(dir, name)
			rrel := path.Join(rel, name)
			if !filepath.IsLocal(filepath.FromSlash(rrel)) {
				return fmt.Errorf("sftp download %s: unsafe remote name %q", dir, name)
			}
			key := strings.ToLower(rrel)
			if prev, dup := seen[key]; dup {
				return errors.New(i18n.T("sftp.name_collision", dir, prev, name))
			}
			seen[key] = name
			switch {
			case fi.Mode()&fs.ModeSymlink != 0:
				t, err := rfs.Stat(rp)
				if err != nil || !t.Mode().IsRegular() {
					p.skipped++
					continue
				}
				p.items = append(p.items, item{rel: rrel, src: rp, size: t.Size(), mode: t.Mode()})
				p.total += t.Size()
			case fi.IsDir():
				p.items = append(p.items, item{rel: rrel, src: rp, dir: true, mode: fi.Mode()})
				if err := walk(rp, rrel); err != nil {
					return err
				}
			case fi.Mode().IsRegular():
				p.items = append(p.items, item{rel: rrel, src: rp, size: fi.Size(), mode: fi.Mode()})
				p.total += fi.Size()
			default:
				p.skipped++
			}
		}
		return nil
	}
	if err := walk(root, ""); err != nil {
		return nil, err
	}
	return p, nil
}

// Download copies the remote file to the local file localPath (parent
// directories are created), or the remote directory recursively into the local
// directory localPath (created). A file is written to a uniquely named temporary
// file ".<name>.<random>.part" in the target folder and renamed when complete; it
// is removed on error or cancellation. Downloaded files get the remote permission
// bits (masked with 0666, at least 0600; not applied on Windows), created
// directories 0755 (0700 when the remote one is private). Symlinks to files are
// downloaded as files; symlinked directories inside a tree and special files are
// skipped (counted in Progress.Skipped). Remote names that could escape localPath,
// or that collide when compared case-insensitively, make the whole download fail
// before anything is written; so does an existing symlink inside the target tree.
// Cancelling ctx stops the transfer promptly and returns ctx.Err().
func (c *Client) Download(ctx context.Context, remote, localPath string, prog ProgressFunc) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fi, err := c.sc.Stat(remote) // a symlink given by the user is followed
	if err != nil {
		return fmt.Errorf("sftp download %s: %w", remote, err)
	}
	if fi.IsDir() {
		return c.downloadDir(ctx, remote, localPath, fi.Mode(), prog)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("sftp download %s: not a regular file", remote)
	}
	t := newTracker(prog, fi.Size(), 0)
	name := path.Base(path.Clean(remote))
	if err := c.downloadFile(ctx, remote, localPath, name, fi.Mode(), "", t); err != nil {
		return err
	}
	t.finish()
	return nil
}

func (c *Client) downloadDir(ctx context.Context, remote, localPath string, rootMode fs.FileMode, prog ProgressFunc) error {
	pl, err := planDownload(ctx, c.sc, remote)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(localPath, downloadDirPerm(rootMode)); err != nil {
		return fmt.Errorf("sftp download: %w", err)
	}
	t := newTracker(prog, pl.total, pl.skipped)
	for _, it := range pl.items {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest := filepath.Join(localPath, filepath.FromSlash(it.rel))
		if !within(localPath, dest) {
			return fmt.Errorf("sftp download: unsafe target path for %q", it.rel)
		}
		if it.dir {
			if err := checkNoSymlinks(localPath, dest); err != nil {
				return fmt.Errorf("sftp download: %w", err)
			}
			if err := os.MkdirAll(dest, downloadDirPerm(it.mode)); err != nil {
				return fmt.Errorf("sftp download: %w", err)
			}
			continue
		}
		if err := c.downloadFile(ctx, it.src, dest, it.rel, it.mode, localPath, t); err != nil {
			return err
		}
	}
	t.finish()
	return nil
}

// within reports whether target is root or lies below it.
func within(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || filepath.IsLocal(rel)
}

// downloadFile fetches one file. root, when not empty, is the download root below which no
// existing path component may be a symlink.
func (c *Client) downloadFile(ctx context.Context, remote, target, name string, mode fs.FileMode, root string, t *tracker) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.start(name)
	dir := filepath.Dir(target)
	if root != "" {
		if err := checkNoSymlinks(root, dir); err != nil {
			return fmt.Errorf("sftp download: %w", err)
		}
	}
	rf, err := c.sc.Open(remote)
	if err != nil {
		return fmt.Errorf("sftp download %s: %w", remote, err)
	}
	var fin <-chan struct{} // closed when the copy goroutine has returned; nil: none was started
	defer func() {
		// WriteTo holds the remote file's lock for the whole copy: close it only afterwards.
		afterFinished(fin, func() { rf.Close() })
	}()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("sftp download: %w", err)
	}
	// A private temporary name never collides with a real remote file ("x" and "x.part").
	lf, err := os.CreateTemp(dir, "."+truncRunes(filepath.Base(target), 60)+".*"+partSuffix)
	if err != nil {
		return fmt.Errorf("sftp download: %w", err)
	}
	part := lf.Name()
	local := &onceCloser{c: lf}
	// Cancellation closes the local handle: a blocked write fails at once.
	stop := context.AfterFunc(ctx, func() { local.Close() })
	defer func() {
		stop()
		if err != nil {
			local.Close()
			os.Remove(part)
			if cerr := ctx.Err(); cerr != nil {
				err = cerr
			}
		}
	}()
	fin, err = runInterruptible(ctx, func() error {
		_, e := rf.WriteTo(&ctxWriter{ctx: ctx, w: lf, t: t})
		return e
	}, func() { local.Close() })
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("sftp download %s: %w", remote, err)
	}
	if !stop() { // the context ended after the copy: the handle may already be closed
		return ctx.Err()
	}
	if !isWindows {
		_ = lf.Chmod(downloadFilePerm(mode)) // best effort
	}
	if err = local.Close(); err != nil {
		return fmt.Errorf("sftp download %s: %w", remote, err)
	}
	if err = os.Rename(part, target); err != nil {
		return fmt.Errorf("sftp download %s: %w", remote, err)
	}
	t.fileDone()
	return nil
}

// ------------------------------------------------------------------ upload

// planUpload walks the local tree below root (which should be symlink-free, see
// filepath.EvalSymlinks). Non-regular files are counted as skipped; symlinks are followed
// only when they point to regular files inside root: a link to a file elsewhere (a key, a
// password file) is never sent as part of a folder.
func planUpload(ctx context.Context, root string) (*plan, error) {
	p := &plan{}
	err := filepath.WalkDir(root, func(fp string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(root, fp)
		if err != nil {
			return err
		}
		if rel == "." {
			rel = ""
		}
		rel = filepath.ToSlash(rel)
		switch {
		case d.IsDir():
			info, err := d.Info()
			if err != nil {
				return err
			}
			p.items = append(p.items, item{rel: rel, src: fp, dir: true, mode: info.Mode()})
		case d.Type()&fs.ModeSymlink != 0:
			st, err := os.Stat(fp)
			if err != nil || !st.Mode().IsRegular() {
				p.skipped++
				return nil
			}
			real, err := filepath.EvalSymlinks(fp)
			if err != nil || !within(root, real) {
				p.skipped++
				return nil
			}
			p.items = append(p.items, item{rel: rel, src: fp, size: st.Size(), mode: st.Mode()})
			p.total += st.Size()
		case d.Type().IsRegular():
			info, err := d.Info()
			if err != nil {
				return err
			}
			p.items = append(p.items, item{rel: rel, src: fp, size: info.Size(), mode: info.Mode()})
			p.total += info.Size()
		default:
			p.skipped++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Upload copies the local file or directory (recursively) to
// remoteDir/<base(local)>; remoteDir must exist. Files are written to a uniquely
// named "<target>.<random>.part" file and renamed when complete (an existing target
// is replaced); the .part file is removed on error or cancellation. The permissions are
// set before any data is written; when that is refused and the intended mode is more
// private than 0644 the upload fails instead of exposing the data. Uploaded files keep
// the local permission bits (0644 on Windows, setuid/setgid/sticky are dropped).
// Special files, symlinks that do not point to regular files and symlinks inside a
// folder that lead outside of it are skipped and counted in Progress.Skipped.
// Cancelling ctx returns ctx.Err().
func (c *Client) Upload(ctx context.Context, local, remoteDir string, prog ProgressFunc) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	abs, err := filepath.Abs(local)
	if err != nil {
		return fmt.Errorf("sftp upload: %w", err)
	}
	base := filepath.Base(abs)
	if base == "." || base == ".." || base == string(filepath.Separator) || base == "" || filepath.VolumeName(abs) == abs {
		return fmt.Errorf("sftp upload: cannot upload %q", local)
	}
	st, err := os.Stat(abs) // a symlink given by the user is followed
	if err != nil {
		return fmt.Errorf("sftp upload: %w", err)
	}
	target := path.Join(remoteDir, base)

	if st.Mode().IsRegular() {
		t := newTracker(prog, st.Size(), 0)
		if err := c.uploadFile(ctx, abs, target, localPerm(st.Mode(), false), base, t); err != nil {
			return err
		}
		t.finish()
		return nil
	}
	if !st.IsDir() {
		return fmt.Errorf("sftp upload %s: not a regular file or directory", local)
	}
	root := abs
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		root = r
	}
	pl, err := planUpload(ctx, root)
	if err != nil {
		return fmt.Errorf("sftp upload: %w", err)
	}
	t := newTracker(prog, pl.total, pl.skipped)
	for _, it := range pl.items {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest := target
		if it.rel != "" {
			dest = path.Join(target, it.rel)
		}
		if it.dir {
			if err := c.ensureRemoteDir(dest, localPerm(it.mode, true)); err != nil {
				return err
			}
			continue
		}
		if err := c.uploadFile(ctx, it.src, dest, localPerm(it.mode, false), it.rel, t); err != nil {
			return err
		}
	}
	t.finish()
	return nil
}

// ensureRemoteDir creates dir (applying perm) unless a directory is already there.
func (c *Client) ensureRemoteDir(dir string, perm fs.FileMode) error {
	err := c.sc.Mkdir(dir)
	if err == nil {
		_ = c.sc.Chmod(dir, perm) // best effort: some servers refuse
		return nil
	}
	if fi, serr := c.sc.Stat(dir); serr == nil && fi.IsDir() {
		return nil
	}
	return fmt.Errorf("sftp mkdir %s: %w", dir, err)
}

// permFloor is the mode a server typically gives a new file; an intended mode that contains
// all of its bits is no more private than that.
const permFloor fs.FileMode = 0o644

func (c *Client) uploadFile(ctx context.Context, src, dst string, perm fs.FileMode, name string, t *tracker) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.start(name)
	lf, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("sftp upload: %w", err)
	}
	local := &onceCloser{c: lf}
	defer local.Close()
	// A private name: never clobbers (or exposes the data of) a real remote "<name>.part".
	part := dst + "." + randHex(4) + partSuffix
	rf, err := c.sc.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return fmt.Errorf("sftp upload %s: %w", dst, err)
	}
	var fin <-chan struct{} // closed when the copy goroutine has returned; nil: none was started
	defer func() {
		if err == nil {
			return
		}
		// Removal must wait for a copy that is still blocked on the file.
		afterFinished(fin, func() {
			rf.Close()
			_ = c.sc.Remove(part)
		})
		if cerr := ctx.Err(); cerr != nil {
			err = cerr
		}
	}()
	// Permissions first: the data must never sit in a file with default (maybe wider) rights.
	chmodFailed := rf.Chmod(perm) != nil
	if chmodFailed && perm&permFloor != permFloor {
		return errors.New(i18n.T("sftp.chmod_refused", dst, fmt.Sprintf("%04o", perm)))
	}
	stop := context.AfterFunc(ctx, func() { local.Close() })
	defer stop()
	fin, err = runInterruptible(ctx, func() error {
		_, e := rf.ReadFrom(&ctxReader{ctx: ctx, r: lf, t: t})
		return e
	}, func() { local.Close() })
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("sftp upload %s: %w", dst, err)
	}
	if !stop() {
		return ctx.Err()
	}
	if chmodFailed {
		_ = rf.Chmod(perm) // one more try; the intended mode is not more private than the default
	}
	if err = rf.Close(); err != nil {
		return fmt.Errorf("sftp upload %s: %w", dst, err)
	}
	if err = c.replace(part, dst); err != nil {
		return fmt.Errorf("sftp upload %s: %w", dst, err)
	}
	t.fileDone()
	return nil
}

// replace renames part to dst, replacing an existing file (never a directory). Without the
// atomic posix-rename extension the old file is first moved aside and put back when the
// final rename fails, so a failure never leaves the target missing.
func (c *Client) replace(part, dst string) error {
	if _, ok := c.sc.HasExtension(posixRen); ok && !c.noPosixRename {
		err := c.sc.PosixRename(part, dst)
		if err == nil || !errors.Is(err, sftp.ErrSSHFxOpUnsupported) {
			return err
		}
	}
	fi, err := c.sc.Lstat(dst)
	if err != nil {
		return c.sc.Rename(part, dst)
	}
	if fi.IsDir() {
		return fmt.Errorf("%s is a directory", dst)
	}
	backup := dst + "." + randHex(4) + ".bak"
	if err := c.sc.Rename(dst, backup); err != nil {
		return err
	}
	if err := c.sc.Rename(part, dst); err != nil {
		_ = c.sc.Rename(backup, dst) // restore the old file
		return err
	}
	_ = c.sc.Remove(backup)
	return nil
}
