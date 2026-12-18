package updater

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CleanupDownloads removes what earlier updates left in dir: unfinished downloads (".part",
// left by a crash) and finished downloads (a portable build that was applied, a setup program
// that was started), when they are older than maxAge. Only files this package names are
// touched; errors are ignored (a file may still be in use).
func CleanupDownloads(dir string, maxAge time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	now := time.Now()
	for _, e := range entries {
		name := e.Name()
		ours := (strings.HasPrefix(name, ".jumpossh-update-") && strings.HasSuffix(name, ".part")) ||
			strings.HasPrefix(name, "jumpossh-update-")
		if !ours || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) < maxAge {
			continue
		}
		_ = os.Remove(filepath.Join(dir, name))
	}
}
