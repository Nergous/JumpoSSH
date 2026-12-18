package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// setup creates an "installed" exe and a downloaded replacement in separate dirs.
func setup(t *testing.T) (newFile, exe string) {
	t.Helper()
	appDir := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe = filepath.Join(appDir, "jumpossh.exe")
	newFile = filepath.Join(t.TempDir(), "jumpossh-update-1.2.0")
	writeFile(t, exe, "OLD")
	writeFile(t, newFile, "NEW")
	return newFile, exe
}

func noLeftovers(t *testing.T, exe string, allowed ...string) {
	t.Helper()
	ents, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		t.Fatal(err)
	}
	ok := map[string]bool{filepath.Base(exe): true}
	for _, a := range allowed {
		ok[a] = true
	}
	for _, e := range ents {
		if !ok[e.Name()] {
			t.Errorf("unexpected leftover %q", e.Name())
		}
	}
}

func TestApplyBothStyles(t *testing.T) {
	for _, win := range []bool{false, true} {
		name := "unix"
		if win {
			name = "windows"
		}
		t.Run(name, func(t *testing.T) {
			newFile, exe := setup(t)
			if err := apply(newFile, exe, win); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, exe); got != "NEW" {
				t.Fatalf("exe content %q", got)
			}
			if win {
				if got := readFile(t, exe+".old"); got != "OLD" {
					t.Fatalf(".old content %q", got)
				}
				CleanupOld(exe)
				if exists(exe + ".old") {
					t.Fatal(".old not removed by CleanupOld")
				}
			}
			if exists(newFile) {
				t.Error("downloaded file should be consumed")
			}
			noLeftovers(t, exe)
		})
	}
}

func TestApplyPublic(t *testing.T) {
	newFile, exe := setup(t)
	if err := Apply(newFile, exe); err != nil {
		t.Fatal(err)
	}
	if readFile(t, exe) != "NEW" {
		t.Fatal("not replaced")
	}
	if runtime.GOOS == "windows" && readFile(t, exe+".old") != "OLD" {
		t.Fatal(".old missing on windows")
	}
}

func TestApplyReplacesStaleOld(t *testing.T) {
	newFile, exe := setup(t)
	writeFile(t, exe+".old", "STALE")
	if err := apply(newFile, exe, true); err != nil {
		t.Fatal(err)
	}
	if readFile(t, exe) != "NEW" || readFile(t, exe+".old") != "OLD" {
		t.Fatal("stale .old not replaced")
	}
}

func TestApplyMissingNewFileLeavesExe(t *testing.T) {
	_, exe := setup(t)
	missing := filepath.Join(t.TempDir(), "nope")
	for _, win := range []bool{false, true} {
		if err := apply(missing, exe, win); err == nil {
			t.Fatal("expected error")
		}
		if readFile(t, exe) != "OLD" {
			t.Fatal("exe changed")
		}
		noLeftovers(t, exe)
	}
}

func TestApplyEmptyNewFileRejected(t *testing.T) {
	newFile, exe := setup(t)
	writeFile(t, newFile, "")
	if err := Apply(newFile, exe); err == nil {
		t.Fatal("expected error")
	}
	if readFile(t, exe) != "OLD" {
		t.Fatal("exe changed")
	}
}

func TestApplyWindowsRollback(t *testing.T) {
	newFile, exe := setup(t)
	calls := 0
	orig := renameFn
	renameFn = func(from, to string) error {
		calls++
		switch calls {
		case 2: // staged -> exe fails
			return errors.New("simulated move failure")
		}
		return orig(from, to)
	}
	defer func() { renameFn = orig }()

	err := apply(newFile, exe, true)
	if err == nil || err.Error() != "simulated move failure" {
		t.Fatalf("got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected exe->old, staged->exe, rollback: %d calls", calls)
	}
	if got := readFile(t, exe); got != "OLD" {
		t.Fatalf("exe not restored: %q", got)
	}
	if exists(exe + ".old") {
		t.Error(".old should be rolled back")
	}
	if !exists(newFile) {
		t.Error("source file must survive a failed apply")
	}
	noLeftovers(t, exe)
}

func TestApplyWindowsFirstRenameFails(t *testing.T) {
	newFile, exe := setup(t)
	orig := renameFn
	renameFn = func(from, to string) error { return errors.New("locked") }
	defer func() { renameFn = orig }()
	if err := apply(newFile, exe, true); err == nil {
		t.Fatal("expected error")
	}
	if readFile(t, exe) != "OLD" {
		t.Fatal("exe changed")
	}
	noLeftovers(t, exe)
}

func TestApplyUnixRenameFailsKeepsExe(t *testing.T) {
	newFile, exe := setup(t)
	orig := renameFn
	renameFn = func(from, to string) error { return errors.New("boom") }
	defer func() { renameFn = orig }()
	if err := apply(newFile, exe, false); err == nil {
		t.Fatal("expected error")
	}
	if readFile(t, exe) != "OLD" {
		t.Fatal("exe changed")
	}
	noLeftovers(t, exe)
}

func TestApplyMissingDirNeedsInstaller(t *testing.T) {
	newFile, _ := setup(t)
	exe := filepath.Join(t.TempDir(), "does-not-exist", "jumpossh.exe")
	for _, win := range []bool{false, true} {
		if err := apply(newFile, exe, win); !errors.Is(err, ErrNeedsInstaller) {
			t.Fatalf("got %v, want ErrNeedsInstaller", err)
		}
	}
	if !exists(newFile) {
		t.Fatal("source consumed")
	}
}

func TestApplyReadOnlyDirNeedsInstaller(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permission bits are not reliable on Windows; the missing-directory test covers the probe")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	newFile, exe := setup(t)
	dir := filepath.Dir(exe)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	if err := Apply(newFile, exe); !errors.Is(err, ErrNeedsInstaller) {
		t.Fatalf("got %v, want ErrNeedsInstaller", err)
	}
	if readFile(t, exe) != "OLD" {
		t.Fatal("exe changed")
	}
}

func TestApplyKeepsExecutableMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	newFile, exe := setup(t)
	if err := os.Chmod(newFile, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Apply(newFile, exe); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(exe)
	if err != nil || st.Mode().Perm()&0o111 == 0 {
		t.Fatalf("new exe is not executable: %v %v", st, err)
	}
}

func TestCleanupOldIgnoresMissing(t *testing.T) {
	CleanupOld("")
	CleanupOld(filepath.Join(t.TempDir(), "none.exe"))
	_, exe := setup(t)
	writeFile(t, exe+".old", "x")
	CleanupOld(exe)
	if exists(exe+".old") || !exists(exe) {
		t.Fatal("CleanupOld must remove only .old")
	}
}

// ---- Restart / RunInstaller: only error paths; nothing is ever started ----

func TestRestartErrors(t *testing.T) {
	if err := Restart(""); err == nil {
		t.Fatal("empty path accepted")
	}
	if err := Restart(filepath.Join(t.TempDir(), "missing-binary")); err == nil {
		t.Fatal("missing binary accepted")
	}
}

func TestRunInstallerErrors(t *testing.T) {
	dir := t.TempDir()
	notExe := filepath.Join(dir, "setup.txt")
	writeFile(t, notExe, "x")
	for _, p := range []string{"", filepath.Join(dir, "missing.exe"), notExe, dir} {
		if err := RunInstaller(p); err == nil {
			t.Errorf("RunInstaller(%q) = nil", p)
		}
	}
}
