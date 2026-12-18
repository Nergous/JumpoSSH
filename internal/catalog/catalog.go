// Package catalog is the saved server list: servers.json for servers, groups, routes and
// settings, the system credential store for the passwords.
//
// When no credential store is available (Secrets == nil) passwords stay in the file. Files of
// older versions (servers.txt, jumps.txt) are converted on the first start.
//
// All methods are safe for concurrent use.
package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"jumpossh/internal/i18n"
	"jumpossh/internal/secrets"
)

const (
	// ConfigFile is the current settings file.
	ConfigFile = "servers.json"
	// ServersFile and JumpsFile are the files of version 1.x, converted on the first start.
	ServersFile = "servers.txt"
	JumpsFile   = "jumps.txt"
)

// ErrConflict is returned by UpdateIf when the file was changed since the caller read it.
var ErrConflict error = conflictError{}

type conflictError struct{}

func (conflictError) Error() string { return i18n.T("app.config_changed") }

// Catalog keeps the configuration in Dir.
type Catalog struct {
	Dir     string
	Secrets secrets.Store // nil: passwords live in the file

	mu    sync.Mutex
	ready bool
	// cache holds what the credential store said for each endpoint ID ("" = no password), so the
	// (slow) store is asked once per endpoint and process. Errors are never cached.
	cache map[string]string
}

func (c *Catalog) path(name string) string { return filepath.Join(c.Dir, name) }

// InSecureStore reports whether passwords are kept in the credential store.
func (c *Catalog) InSecureStore() bool { return c.Secrets != nil }

// secretKey is the credential store account of an endpoint. The ID, not the login, names it,
// so two rows with the same login can have different passwords and a rename keeps the password.
func secretKey(id string) string { return "id:" + id }

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// --- password cache -----------------------------------------------------------

func (c *Catalog) remember(id, pw string) {
	if c.cache == nil {
		c.cache = map[string]string{}
	}
	c.cache[id] = pw
}

// lookup returns the saved password of an endpoint ("" when there is none). A failing store
// is an error (and is not cached); a missing item is not.
func (c *Catalog) lookup(id string) (string, error) {
	if pw, ok := c.cache[id]; ok {
		return pw, nil
	}
	pw, err := c.Secrets.Get(secretKey(id))
	switch {
	case err == nil:
		c.remember(id, pw)
		return pw, nil
	case errors.Is(err, secrets.ErrNotFound):
		c.remember(id, "")
		return "", nil
	}
	return "", err
}

// forget removes the secret of an endpoint from the store and the cache.
func (c *Catalog) forget(id string) {
	if err := c.Secrets.Delete(secretKey(id)); err != nil {
		delete(c.cache, id) // unknown state: ask the store next time
		return
	}
	c.remember(id, "")
}

// --- reading ------------------------------------------------------------------

func emptyConfig() *Config {
	return &Config{
		Version:  currentVersion,
		Settings: Settings{CheckUpdates: true},
		Routes:   []Route{},
		Groups:   []Group{},
		Servers:  []Server{},
	}
}

func revisionOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// readConfigRev reads servers.json as it is (passwords only if the file holds them) together
// with its revision. A missing file is an empty config with the revision "".
func (c *Catalog) readConfigRev() (*Config, string, error) {
	p := c.path(ConfigFile)
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return emptyConfig(), "", nil
	}
	if err != nil {
		return nil, "", errors.New(i18n.T("model.read_error", p, err))
	}
	cfg := emptyConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, "", errors.New(i18n.T("model.read_error", p, err))
	}
	if cfg.Version > currentVersion {
		return nil, "", errors.New(i18n.T("model.newer_version", p))
	}
	cfg.Normalize()
	return cfg, revisionOf(data), nil
}

func (c *Catalog) readConfig() (*Config, error) {
	cfg, _, err := c.readConfigRev()
	return cfg, err
}

// Load returns the configuration with every password filled in.
func (c *Catalog) Load() (*Config, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfg, _, err := c.loadRevLocked()
	return cfg, err
}

// LoadWithRevision is Load plus the revision of the file the configuration was read from
// (a hash of its bytes, "" for a missing file). Pass it to UpdateIf to detect changes made
// in the meantime.
func (c *Catalog) LoadWithRevision() (*Config, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loadRevLocked()
}

func (c *Catalog) loadRevLocked() (*Config, string, error) {
	if err := c.prepare(); err != nil {
		return nil, "", err
	}
	cfg, rev, err := c.readConfigRev()
	if err != nil {
		return nil, "", err
	}
	if c.Secrets != nil {
		cfg.Endpoints(func(e *Endpoint) {
			if e.Password != "" {
				return // could not be moved to the store yet: the file still holds it
			}
			pw, gerr := c.lookup(e.ID)
			if gerr != nil {
				// The store failed: the password may well exist. Remember that, so that a
				// save does not take the empty value for "no password" and delete it.
				if cfg.unreadable == nil {
					cfg.unreadable = map[string]bool{}
				}
				cfg.unreadable[e.ID] = true
				return
			}
			e.Password = pw
		})
	}
	return cfg, rev, nil
}

func (c *Catalog) loadLocked() (*Config, error) {
	cfg, _, err := c.loadRevLocked()
	return cfg, err
}

// Update reads the configuration, lets fn change it and saves the result, all under one lock,
// so that concurrent changes cannot overwrite each other. Nothing is saved when fn fails.
func (c *Catalog) Update(fn func(*Config) error) error { return c.UpdateIf("", fn) }

// UpdateIf is Update that first checks the file against revision (see LoadWithRevision):
// when revision is not empty and the file is no longer the one that was read, ErrConflict is
// returned and nothing is changed.
func (c *Catalog) UpdateIf(revision string, fn func(*Config) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfg, rev, err := c.loadRevLocked()
	if err != nil {
		return err
	}
	if revision != "" && revision != rev {
		return ErrConflict
	}
	if err := fn(cfg); err != nil {
		return err
	}
	return c.saveLocked(cfg)
}

// --- writing ------------------------------------------------------------------

func strip(cfg *Config) *Config {
	out := cfg.Clone()
	out.Endpoints(func(e *Endpoint) { e.Password = "" })
	return out
}

func (c *Catalog) writeConfig(cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(c.path(ConfigFile), append(data, '\n'))
}

// WriteFileAtomic replaces path through a temp file in the same folder (owner-only), so a
// crash or a full disk never leaves a half-written file behind.
func WriteFileAtomic(path string, data []byte) error { return writeAtomic(path, data) }

// writeAtomic replaces path through a temp file in the same folder (UTF-8, owner-only).
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// Save validates and stores cfg. Passwords go to the credential store; when the store refuses
// one, the passwords written so far are restored and the file is left alone.
//
// A stored password is removed only when its endpoint is gone from cfg or was marked with
// Config.ClearPassword; an empty Password alone never deletes it.
func (c *Catalog) Save(cfg *Config) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.prepare(); err != nil {
		return err
	}
	return c.saveLocked(cfg)
}

func (c *Catalog) saveLocked(cfg *Config) error {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}
	if c.Secrets == nil {
		return c.writeConfig(cfg)
	}

	desired := map[string]string{}
	present := map[string]bool{}
	cfg.Endpoints(func(e *Endpoint) {
		present[e.ID] = true
		if e.Password != "" {
			desired[e.ID] = e.Password
		}
	})

	old, _ := c.readConfig() // nil when unreadable: then nothing is cleaned up

	type previous struct {
		value string
		had   bool
		known bool // false: the store could not tell what was there, so it cannot be restored
	}
	changed := map[string]previous{}
	rollback := func() {
		for id, p := range changed {
			switch {
			case !p.known:
			case p.had:
				_ = c.Secrets.Set(secretKey(id), p.value)
			default:
				_ = c.Secrets.Delete(secretKey(id))
			}
		}
	}
	for id, pw := range desired {
		cur, err := c.lookup(id)
		if err == nil && cur == pw {
			continue
		}
		if err := c.Secrets.Set(secretKey(id), pw); err != nil {
			rollback()
			return errors.New(i18n.T("model.store_error", err))
		}
		changed[id] = previous{value: cur, had: cur != "", known: err == nil}
	}
	if err := c.writeConfig(strip(cfg)); err != nil {
		rollback()
		return err
	}
	for id, pw := range desired {
		c.remember(id, pw)
	}

	// Passwords of rows that were removed or cleared on purpose. A leftover item would be
	// harmless; the file no longer refers to it. Rows whose password merely could not be read
	// are not touched.
	if old != nil {
		old.Endpoints(func(e *Endpoint) {
			if !present[e.ID] {
				c.forget(e.ID)
			}
		})
	}
	for id := range cfg.cleared {
		if _, keep := desired[id]; !keep {
			c.forget(id)
		}
	}
	cfg.cleared = nil
	return nil
}

// --- preparation: legacy files, passwords left in the file ----------------------

// prepare converts files of older versions once. Must be called with c.mu held.
func (c *Catalog) prepare() error {
	if c.ready {
		return nil
	}
	if exists(c.path(ConfigFile)) {
		cfg, err := c.readConfig()
		if err != nil {
			return err
		}
		if c.Secrets != nil && hasInline(cfg) {
			_ = c.moveInline(cfg) // on failure the file keeps the passwords and the next start retries
		}
		c.ready = true
		return nil
	}
	if exists(c.path(ServersFile)) || exists(c.path(JumpsFile)) {
		if err := c.migrateLegacy(); err != nil {
			return err
		}
	}
	c.ready = true
	return nil
}

func hasInline(cfg *Config) bool {
	found := false
	cfg.Endpoints(func(e *Endpoint) {
		if e.Password != "" {
			found = true
		}
	})
	return found
}

// moveInline stores the passwords found in the file and rewrites the file without them. The file
// is touched only after every password was stored and read back.
func (c *Catalog) moveInline(cfg *Config) error {
	vals := map[string]string{}
	cfg.Endpoints(func(e *Endpoint) {
		if e.Password != "" {
			vals[e.ID] = e.Password
		}
	})
	for id, pw := range vals {
		if err := c.Secrets.Set(secretKey(id), pw); err != nil {
			return err
		}
		if got, err := c.Secrets.Get(secretKey(id)); err != nil || got != pw {
			return fmt.Errorf("password of %s was not stored", id)
		}
	}
	if err := c.writeConfig(strip(cfg)); err != nil {
		return err
	}
	for id, pw := range vals {
		c.remember(id, pw)
	}
	return nil
}

// Purge removes the saved passwords of every listed entry from the credential store (used on uninstall).
func (c *Catalog) Purge() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Secrets == nil {
		return nil
	}
	if err := c.prepare(); err != nil {
		return err
	}
	cfg, err := c.readConfig()
	if err != nil {
		return err
	}
	c.cache = nil
	var first error
	drop := func(acc string) {
		if err := c.Secrets.Delete(acc); err != nil && first == nil {
			first = err
		}
	}
	cfg.Endpoints(func(e *Endpoint) {
		drop(secretKey(e.ID))
		drop(secrets.Account(e.User, e.Host, e.Port)) // accounts of version 1.x
	})
	return first
}
