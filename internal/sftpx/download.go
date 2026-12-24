package sftpx

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"jumpossh/internal/i18n"
)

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
	if err != nil || (rel != "." && !filepath.IsLocal(rel)) {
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
