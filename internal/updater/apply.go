package updater

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// renameFn is os.Rename; tests replace it to simulate failures of individual renames.
var renameFn = os.Rename

// Apply replaces the executable at exePath with newFile.
//
// The new file is first copied into exePath's directory (so the final rename never crosses
// volumes and the source is untouched if anything fails). Creating that copy doubles as the
// writability probe: when the directory cannot be written, ErrNeedsInstaller is returned and
// nothing was changed. On Windows the running exe is renamed to exePath+".old" (remove it
// with CleanupOld at the next start) and the copy is moved into place, rolling the first
// rename back if the second fails. On other systems the copy is renamed over the old file
// atomically. On success newFile is removed (best effort). On every failure path exePath
// still holds the previous, working executable.
func Apply(newFile, exePath string) error {
	return apply(newFile, exePath, runtime.GOOS == "windows")
}

func apply(newFile, exePath string, windowsStyle bool) error {
	src, err := os.Open(newFile)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("%w: %s", fs.ErrInvalid, newFile)
	}

	dir := filepath.Dir(exePath)
	staged, err := os.CreateTemp(dir, filepath.Base(exePath)+".new-*")
	if err != nil {
		// Cannot create files next to the executable (missing dir, read-only, ACL).
		return fmt.Errorf("%w: %v", ErrNeedsInstaller, err)
	}
	stagedName := staged.Name()
	ok := false
	defer func() {
		if !ok {
			staged.Close()
			os.Remove(stagedName)
		}
	}()
	n, err := io.Copy(staged, src)
	if err != nil {
		return err
	}
	if n != info.Size() {
		return io.ErrShortWrite
	}
	if err := staged.Sync(); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	mode := os.FileMode(0o755)
	if old, err := os.Stat(exePath); err == nil {
		mode = old.Mode().Perm() | 0o111
	}
	if err := os.Chmod(stagedName, mode); err != nil {
		return err
	}

	if windowsStyle {
		err = swapWindows(stagedName, exePath)
	} else {
		err = renameFn(stagedName, exePath)
	}
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("%w: %v", ErrNeedsInstaller, err)
		}
		return err
	}
	ok = true
	src.Close()
	os.Remove(newFile)
	return nil
}

// swapWindows moves the running exe out of the way (allowed on Windows, deleting it is
// not) and puts staged in its place; the first rename is undone when the second fails.
func swapWindows(staged, exePath string) error {
	oldPath := exePath + ".old"
	os.Remove(oldPath) // stale leftover from an earlier update; ignore failure
	hadOld := true
	if err := renameFn(exePath, oldPath); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		hadOld = false // nothing to move aside, just install
	}
	if err := renameFn(staged, exePath); err != nil {
		if hadOld {
			if rerr := renameFn(oldPath, exePath); rerr != nil {
				return fmt.Errorf("%w (rollback failed: %v)", err, rerr)
			}
		}
		return err
	}
	return nil
}

// CleanupOld removes the exePath+".old" left by a previous Apply. Errors are ignored
// (the file may still be locked by the exiting old process); call it at startup.
func CleanupOld(exePath string) {
	if exePath == "" {
		return
	}
	os.Remove(exePath + ".old")
}
