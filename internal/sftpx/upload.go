package sftpx

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/pkg/sftp"

	"jumpossh/internal/i18n"
)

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
