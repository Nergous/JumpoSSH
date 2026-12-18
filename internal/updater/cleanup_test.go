package updater

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupDownloads(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	mk := func(name string, mod time.Time) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
		return p
	}
	oldPart := mk(".jumpossh-update-123.part", old)
	oldSetup := mk("jumpossh-update-1.2.0-setup.exe", old)
	freshPart := mk(".jumpossh-update-456.part", time.Now())
	other := mk("notes.txt", old)
	if err := os.Mkdir(filepath.Join(dir, "jumpossh-update-dir"), 0o700); err != nil {
		t.Fatal(err)
	}

	CleanupDownloads(dir, 24*time.Hour)

	for _, p := range []string{oldPart, oldSetup} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s must be removed", p)
		}
	}
	for _, p := range []string{freshPart, other, filepath.Join(dir, "jumpossh-update-dir")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s must stay: %v", p, err)
		}
	}
	CleanupDownloads(filepath.Join(dir, "missing"), time.Hour) // must not panic
}
