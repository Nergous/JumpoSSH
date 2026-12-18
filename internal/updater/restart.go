package updater

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Restart starts exePath with args as a detached process (it is not waited for and survives
// the current process). The caller quits the application afterwards.
func Restart(exePath string, args ...string) error {
	if exePath == "" {
		return errors.New("empty executable path")
	}
	return startDetached(exePath, args...)
}

// RunInstaller starts the downloaded setup program (Windows only) detached. The path must
// be an existing .exe file; the caller quits the application so setup can replace it.
func RunInstaller(path string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("%w: installer is only supported on windows", ErrNeedsInstaller)
	}
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return fmt.Errorf("%s: not an .exe file", path)
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("%s: not a regular file", path)
	}
	return startDetached(path)
}

func startDetached(path string, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w: %v", errStart, err)
	}
	// Release the process handle: we never Wait, and the child must outlive us.
	return cmd.Process.Release()
}

var errStart error = &msgError{"upd.start"}
