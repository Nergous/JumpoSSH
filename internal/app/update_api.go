package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"jumpossh/internal/i18n"
	"jumpossh/internal/updater"
)

// updatePublicKey is the base64 ed25519 public key that update manifests must be signed with
// (build time: -ldflags "-X jumpossh/internal/app.updatePublicKey=..."). Empty: unsigned manifests are accepted.
var updatePublicKey = ""

// UpdateInfo is the answer of CheckUpdate.
type UpdateInfo struct {
	Available bool   `json:"available"`
	Current   string `json:"current"`
	Version   string `json:"version"`
	Notes     string `json:"notes"`
	// Configured is false when there is no update address (nothing to check).
	Configured bool `json:"configured"`
	// CanInstall is false when this installation cannot replace itself (a system package on
	// Linux, a read-only folder without a setup program): the update then comes from the
	// package manager or the download page.
	CanInstall bool `json:"canInstall"`
	// Sessions is how many connections are open: the installation restarts the program.
	Sessions int `json:"sessions"`
}

// canSelfUpdate tells whether the program can replace its own executable (the folder is
// writable) or, on Windows, hand over to the setup program the update brings.
func canSelfUpdate(hasInstaller bool) bool {
	if goruntime.GOOS == "windows" && hasInstaller {
		return true
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	f, err := os.CreateTemp(filepath.Dir(exe), ".jumpossh-probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// UpdateEvent is the payload of "update:progress".
type UpdateEvent struct {
	State   string `json:"state"` // downloading | applying | restarting | error
	Done    int64  `json:"done"`
	Total   int64  `json:"total"`
	Message string `json:"message"`
}

// updateState is what CheckUpdate found and whether an installation is running.
type updateState struct {
	mu      sync.Mutex
	pending *updater.Update
	busy    bool
}

// updateOptions builds the updater options; a key that cannot be decoded blocks updates
// altogether (a broken build must not silently fall back to unsigned manifests).
func updateOptions() (updater.Options, error) {
	if strings.TrimSpace(updatePublicKey) == "" {
		return updater.Options{}, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(updatePublicKey))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return updater.Options{}, errors.New(i18n.T("app.update_bad_key"))
	}
	return updater.Options{PublicKey: ed25519.PublicKey(raw)}, nil
}

func (a *App) updateURL() string {
	cfg, err := a.cat.Load()
	if err == nil && cfg.Settings.UpdateURL != "" {
		return cfg.Settings.UpdateURL
	}
	return defaultUpdateURL
}

// CheckUpdate asks the update server whether a newer version exists.
func (a *App) CheckUpdate() (UpdateInfo, error) {
	info := UpdateInfo{Current: version}
	url := a.updateURL()
	if url == "" {
		return info, nil
	}
	info.Configured = true
	opts, err := updateOptions()
	if err != nil {
		return info, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	u, err := updater.Check(ctx, url, version, opts)
	if err != nil {
		return info, err
	}
	a.upd.mu.Lock()
	a.upd.pending = u
	a.upd.mu.Unlock()
	if u != nil {
		info.Available, info.Version, info.Notes = true, u.Version, u.Notes
		info.CanInstall = canSelfUpdate(u.InstallerURL != "")
		info.Sessions = a.mgr.Active()
	}
	return info, nil
}

// startUpdateCheck removes the leftovers of a previous update and, in the background, looks for a new version.
func (a *App) startUpdateCheck() {
	if exe, err := os.Executable(); err == nil {
		updater.CleanupOld(exe)
	}
	if dir, err := updater.DownloadDir(); err == nil {
		updater.CleanupDownloads(dir, 24*time.Hour)
	}
	if version == "dev" {
		return
	}
	go func() {
		time.Sleep(3 * time.Second) // do not compete with the first paint
		var announced string
		for {
			// The setting is read every round: switching the check off takes effect without a restart.
			if cfg, err := a.cat.Load(); err == nil && cfg.Settings.CheckUpdates {
				if info, err := a.CheckUpdate(); err == nil {
					announceOnce(&announced, info, func(i UpdateInfo) { a.emit("update:available", i) })
				}
			}
			time.Sleep(updateRecheckEvery)
		}
	}()
}

// updateRecheckEvery is how often a running program asks again: a connection manager is often left open
// for days, and an update found only at startup would never reach it.
const updateRecheckEvery = 6 * time.Hour

// announceOnce emits an available update unless this very version was announced already.
func announceOnce(announced *string, info UpdateInfo, emit func(UpdateInfo)) {
	if !info.Available || info.Version == "" || info.Version == *announced {
		return
	}
	*announced = info.Version
	emit(info)
}

// InstallUpdate downloads, verifies and installs the version found by CheckUpdate, then restarts.
// Progress is reported with "update:progress" events. The restart ends every open connection,
// so with open sessions it refuses unless force is set (the user was told how many are open).
func (a *App) InstallUpdate(force bool) error {
	if n := a.mgr.Active(); n > 0 && !force {
		return errors.New(i18n.T("app.update_sessions", n))
	}
	a.upd.mu.Lock()
	u, busy := a.upd.pending, a.upd.busy
	if u != nil && !busy {
		a.upd.busy = true
	}
	a.upd.mu.Unlock()
	if u == nil {
		return errors.New(i18n.T("app.no_update"))
	}
	if busy {
		return nil
	}
	go func() {
		defer func() { a.upd.mu.Lock(); a.upd.busy = false; a.upd.mu.Unlock() }()
		if err := a.installUpdate(u); err != nil {
			a.emit("update:progress", UpdateEvent{State: "error", Message: err.Error()})
		}
	}()
	return nil
}

func (a *App) installUpdate(u *updater.Update) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	opts, err := updateOptions()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	dir, err := updater.DownloadDir()
	if err != nil {
		return err
	}
	progress := func(done, total int64) {
		a.emit("update:progress", UpdateEvent{State: "downloading", Done: done, Total: total})
	}

	path, err := updater.Download(ctx, u, dir, false, opts, progress)
	if err != nil {
		return err
	}
	a.emit("update:progress", UpdateEvent{State: "applying"})
	// The file was verified while downloading; check it again right before it is used.
	if err := updater.VerifyFile(path, u.SHA256); err != nil {
		return err
	}
	err = updater.Apply(path, exe)
	if errors.Is(err, updater.ErrNeedsInstaller) && (u.InstallerURL == "" || goruntime.GOOS != "windows") {
		// A system package (deb, rpm) or a read-only folder: only the package manager can update it.
		_ = os.Remove(path)
		return errors.New(i18n.T("app.update_manual"))
	}
	if errors.Is(err, updater.ErrNeedsInstaller) {
		// The program folder is not writable (installed for all users): run the installer instead.
		setup, derr := updater.Download(ctx, u, dir, true, opts, progress)
		if derr != nil {
			return derr
		}
		if verr := updater.VerifyFile(setup, u.InstallerSHA256); verr != nil {
			return verr
		}
		if rerr := updater.RunInstaller(setup); rerr != nil {
			return rerr
		}
		a.emit("update:progress", UpdateEvent{State: "restarting"})
		a.ConfirmQuit()
		return nil
	}
	if err != nil {
		return err
	}
	a.emit("update:progress", UpdateEvent{State: "restarting"})
	if err := updater.Restart(exe, os.Args[1:]...); err != nil {
		return err
	}
	a.ConfirmQuit()
	return nil
}
