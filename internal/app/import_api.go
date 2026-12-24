package app

import (
	"errors"
	"os"
	"path/filepath"

	"jumpossh/internal/app/desktop"
	"jumpossh/internal/catalog"
	"jumpossh/internal/i18n"
	"jumpossh/internal/sshconfig"
	"jumpossh/internal/transfer"
)

// --- export / import -----------------------------------------------------------------

// Export writes the lists to a file chosen in a save dialog and returns its path
// ("" when the user cancelled). Passwords are exported only encrypted with passphrase.
func (a *App) Export(includePasswords bool, passphrase string) (string, error) {
	if includePasswords && passphrase == "" {
		return "", errors.New(i18n.T("app.export_need_pass"))
	}
	if includePasswords && len([]rune(passphrase)) < minPassphrase {
		return "", errors.New(i18n.T("app.export_short_pass", minPassphrase))
	}
	cfg, err := a.cat.Load()
	if err != nil {
		return "", err
	}
	if !includePasswords {
		passphrase = "" // a file without passwords is not encrypted
	}
	data, err := transfer.Export(cfg.ToBundle(includePasswords), passphrase)
	if err != nil {
		return "", err
	}
	path, err := desktop.Pick(a.ui, func(h desktop.Host) (string, error) {
		return h.SaveFile(desktop.DialogOptions{Title: i18n.T("app.export_title"), Filename: "jumpossh-export.json", Filters: jsonFilters()})
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := catalog.WriteFileAtomic(path, data); err != nil {
		return "", err
	}
	return path, nil
}

// minPassphrase is enforced here and not only in the dialog: the file protects every saved password.
const minPassphrase = 8

// ImportInfo describes the file chosen for import.
type ImportInfo struct {
	Cancelled bool   `json:"cancelled"`
	Path      string `json:"path"`
	Encrypted bool   `json:"encrypted"`
	Servers   int    `json:"servers"` // known only for files that are not encrypted
	Routes    int    `json:"routes"`
	// Warnings counts what ImportSshConfig left out (entries that were invalid or use features
	// that cannot be imported, such as ProxyCommand).
	Warnings int `json:"warnings"`
}

func importError(err error) error {
	switch {
	case errors.Is(err, transfer.ErrPassphrase):
		return errors.New(i18n.T("app.import_bad_pass"))
	case errors.Is(err, transfer.ErrTooBig):
		return errors.New(i18n.T("app.import_too_big"))
	case errors.Is(err, transfer.ErrFormat):
		return errors.New(i18n.T("app.import_bad_format"))
	}
	return err
}

// ImportPick opens a file dialog and remembers the chosen file for ImportApply.
func (a *App) ImportPick() (ImportInfo, error) {
	path, err := desktop.Pick(a.ui, func(h desktop.Host) (string, error) {
		return h.OpenFile(desktop.DialogOptions{Title: i18n.T("app.import_title"), Filters: jsonFilters()})
	})
	if err != nil {
		return ImportInfo{}, err
	}
	if path == "" {
		return ImportInfo{Cancelled: true}, nil
	}
	if st, err := os.Stat(path); err == nil && st.Size() > transfer.MaxFileSize {
		return ImportInfo{}, importError(transfer.ErrTooBig)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportInfo{}, err
	}
	info, err := a.setImport(data)
	if err != nil {
		return ImportInfo{}, err
	}
	info.Path = path
	return info, nil
}

// setImport validates data as an export file and keeps it for ImportApply.
func (a *App) setImport(data []byte) (ImportInfo, error) {
	info, err := transfer.Inspect(data)
	if err != nil {
		return ImportInfo{}, importError(err)
	}
	a.mu.Lock()
	a.importData = data
	a.mu.Unlock()
	return ImportInfo{Encrypted: info.Encrypted, Servers: info.Servers, Routes: info.Routes}, nil
}

// ImportApply merges (mode "merge") or replaces (mode "replace") the saved lists with
// the file chosen by ImportPick.
func (a *App) ImportApply(passphrase, mode string) (catalog.ImportResult, error) {
	a.mu.Lock()
	data := a.importData
	a.mu.Unlock()
	if data == nil {
		return catalog.ImportResult{}, errors.New(i18n.T("app.import_bad_format"))
	}
	b, err := transfer.Import(data, passphrase)
	if err != nil {
		return catalog.ImportResult{}, importError(err)
	}
	// "replace" first keeps a copy of servers.json (res.Backup); the whole step is atomic.
	res, err := a.cat.Import(b, mode == "replace")
	if err != nil {
		return catalog.ImportResult{}, err
	}
	a.mu.Lock()
	a.importData = nil
	a.mu.Unlock()
	a.tn.Refresh()
	return res, nil
}

// ImportSshConfig lets the user pick an OpenSSH client config (default folder ~/.ssh), converts
// its hosts and ProxyJump chains into an import and remembers it for ImportApply (call
// ImportApply with an empty passphrase and the mode). The result has Path, the counts of
// servers and routes found and Warnings (entries left out or only partly imported).
func (a *App) ImportSshConfig() (ImportInfo, error) {
	opts := desktop.DialogOptions{Title: i18n.T("app.sshconfig_title")}
	if home, err := os.UserHomeDir(); err == nil {
		dir := filepath.Join(home, ".ssh")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			opts.Directory = dir
		}
	}
	path, err := desktop.Pick(a.ui, func(h desktop.Host) (string, error) { return h.OpenFile(opts) })
	if err != nil {
		return ImportInfo{}, err
	}
	if path == "" {
		return ImportInfo{Cancelled: true}, nil
	}
	return a.importSshConfigFile(path, sshconfig.Options{})
}

func (a *App) importSshConfigFile(path string, opt sshconfig.Options) (ImportInfo, error) {
	res, err := sshconfig.ParseFile(path, opt)
	if err != nil {
		return ImportInfo{}, errors.New(i18n.T("app.sshconfig_read", path, err))
	}
	if len(res.Bundle.Servers) == 0 {
		return ImportInfo{}, errors.New(i18n.T("app.sshconfig_none", path))
	}
	data, err := transfer.Export(res.Bundle, "")
	if err != nil {
		return ImportInfo{}, err
	}
	info, err := a.setImport(data)
	if err != nil {
		return ImportInfo{}, err
	}
	info.Path = path
	info.Warnings = res.Warnings
	return info, nil
}

func jsonFilters() []desktop.FileFilter {
	return []desktop.FileFilter{{Name: i18n.T("app.filter_json"), Pattern: "*.json"}}
}
