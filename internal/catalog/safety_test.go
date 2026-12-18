package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"jumpossh/internal/secrets"
	"jumpossh/internal/transfer"
)

// countingStore counts the calls that reach the (slow) credential store.
type countingStore struct {
	secrets.Store
	gets, sets, deletes atomic.Int64
	failSet             string // account whose Set fails
}

func (s *countingStore) Get(a string) (string, error) { s.gets.Add(1); return s.Store.Get(a) }
func (s *countingStore) Set(a, p string) error {
	s.sets.Add(1)
	if s.failSet != "" && a == s.failSet {
		return errors.New("refused")
	}
	return s.Store.Set(a, p)
}
func (s *countingStore) Delete(a string) error { s.deletes.Add(1); return s.Store.Delete(a) }

func twoServers(t *testing.T, st secrets.Store) (*Catalog, *Config) {
	t.Helper()
	c := newCat(t, st)
	cfg := emptyConfig()
	cfg.Servers = []Server{srv("A", "a.example.com", "pa"), srv("B", "b.example.com", "pb")}
	cfg.Routes = []Route{{Name: "R", Hops: []Endpoint{{Host: "j.example.com", User: "ju", Port: 22, Password: "pj"}}}}
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := c.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c, got
}

// A store that cannot be read must never make the next save delete the passwords in it.
func TestUnreadableStoreDoesNotLosePasswords(t *testing.T) {
	st := secrets.NewMemory()
	c, _ := twoServers(t, st)

	// A new process: cold cache, the store refuses to answer.
	c2 := &Catalog{Dir: c.Dir, Secrets: st}
	st.FailGet = errors.New("keyring locked")
	cfg, err := c2.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servers[0].Password != "" || !cfg.PasswordUnreadable(cfg.Servers[0].ID) {
		t.Fatalf("expected an unreadable password: %+v", cfg.Servers[0])
	}
	if err := c2.Update(func(cfg *Config) error { cfg.Servers[0].Favorite = true; return nil }); err != nil {
		t.Fatal(err)
	}
	cl := cfg.Clone() // Clone keeps the "unreadable" marks
	cl.Servers[0].Favorite = true
	if err := c2.Save(cl); err != nil {
		t.Fatal(err)
	}
	if n := len(st.Accounts()); n != 3 {
		t.Fatalf("secrets deleted although the store could not be read: %v", st.Accounts())
	}

	st.FailGet = nil
	c3 := &Catalog{Dir: c.Dir, Secrets: st}
	got, err := c3.Load()
	if err != nil || got.Servers[0].Password != "pa" || got.Servers[1].Password != "pb" || got.Routes[0].Hops[0].Password != "pj" || !got.Servers[0].Favorite {
		t.Fatalf("passwords lost: %v %+v", err, got)
	}
}

func TestExplicitClearAndRemoveWorkEvenWhenUnreadable(t *testing.T) {
	st := secrets.NewMemory()
	c, _ := twoServers(t, st)
	c2 := &Catalog{Dir: c.Dir, Secrets: st}
	st.FailGet = errors.New("keyring locked")
	err := c2.Update(func(cfg *Config) error {
		cfg.ClearPassword(cfg.Servers[0].ID) // the user asked for it
		cfg.Servers = cfg.Servers[:1]        // B removed
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if accs := st.Accounts(); len(accs) != 1 { // only the hop password is left
		t.Errorf("accounts: %v", accs)
	}
}

func TestEmptyPasswordWithoutClearKeepsSecret(t *testing.T) {
	st := secrets.NewMemory()
	c, cfg := twoServers(t, st)
	cfg.Servers[0].Password = ""
	if err := c.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.Load(); got.Servers[0].Password != "pa" {
		t.Errorf("password dropped without an explicit clear: %q", got.Servers[0].Password)
	}
}

func TestPasswordsAreReadOncePerEndpoint(t *testing.T) {
	cs := &countingStore{Store: secrets.NewMemory()}
	c, _ := twoServers(t, cs)
	cs.gets.Store(0)

	for i := 0; i < 5; i++ {
		got, err := c.Load()
		if err != nil || got.Servers[0].Password != "pa" || got.Routes[0].Hops[0].Password != "pj" {
			t.Fatalf("%v %+v", err, got)
		}
	}
	if n := cs.gets.Load(); n != 0 {
		t.Errorf("warm cache must not reach the store, got %d reads", n)
	}

	// A new process reads each endpoint once, however often the list is loaded.
	c2 := &Catalog{Dir: c.Dir, Secrets: cs}
	for i := 0; i < 5; i++ {
		if _, err := c2.Load(); err != nil {
			t.Fatal(err)
		}
	}
	if n := cs.gets.Load(); n != 3 {
		t.Errorf("reads = %d, want 3 (one per endpoint)", n)
	}

	// Saves keep the cache right: a changed and a cleared password show up at once.
	err := c2.Update(func(cfg *Config) error {
		cfg.Servers[0].Password = "new"
		cfg.Servers[1].Password = ""
		cfg.ClearPassword(cfg.Servers[1].ID)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	cs.gets.Store(0)
	got, _ := c2.Load()
	if got.Servers[0].Password != "new" || got.Servers[1].Password != "" {
		t.Errorf("cache out of date: %+v", got.Servers)
	}
	if n := cs.gets.Load(); n != 0 {
		t.Errorf("reads after save = %d", n)
	}
	// ...and the store really holds it.
	if v, _ := cs.Store.Get(secretKey(got.Servers[0].ID)); v != "new" {
		t.Errorf("store has %q", v)
	}
}

func TestReadErrorsAreNotCached(t *testing.T) {
	st := secrets.NewMemory()
	c, _ := twoServers(t, st)
	c2 := &Catalog{Dir: c.Dir, Secrets: st}
	st.FailGet = errors.New("locked")
	if got, _ := c2.Load(); got.Servers[0].Password != "" {
		t.Fatal("password from nowhere")
	}
	st.FailGet = nil
	if got, _ := c2.Load(); got.Servers[0].Password != "pa" {
		t.Errorf("a failed read was cached: %q", got.Servers[0].Password)
	}
}

func TestFailedSaveRestoresStoreAndCache(t *testing.T) {
	cs := &countingStore{Store: secrets.NewMemory()}
	c, cfg := twoServers(t, cs)
	cfg.Servers[0].Password = "changed-a"
	cfg.Servers[1].Password = "changed-b"
	cs.failSet = secretKey(cfg.Servers[1].ID)
	// map order is random: whichever is written first must be restored
	if err := c.Save(cfg); err == nil {
		t.Fatal("expected an error")
	}
	cs.failSet = ""
	got, _ := c.Load()
	if got.Servers[0].Password != "pa" || got.Servers[1].Password != "pb" {
		t.Errorf("cache/store changed by a failed save: %+v", got.Servers)
	}
	fresh, _ := (&Catalog{Dir: c.Dir, Secrets: cs}).Load()
	if fresh.Servers[0].Password != "pa" || fresh.Servers[1].Password != "pb" {
		t.Errorf("store changed by a failed save: %+v", fresh.Servers)
	}
}

func TestUpdateIsAtomic(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	const n = 25
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := c.Update(func(cfg *Config) error {
				cfg.Servers = append(cfg.Servers, srv(fmt.Sprintf("S%d", i), fmt.Sprintf("h%d.example.com", i), "pw"))
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	got, err := c.Load()
	if err != nil || len(got.Servers) != n {
		t.Fatalf("lost updates: %v, %d servers", err, len(got.Servers))
	}
}

func TestUpdateKeepsFileWhenFnFails(t *testing.T) {
	c, _ := twoServers(t, secrets.NewMemory())
	before := read(t, c, ConfigFile)
	boom := errors.New("boom")
	err := c.Update(func(cfg *Config) error { cfg.Servers = nil; return boom })
	if !errors.Is(err, boom) || read(t, c, ConfigFile) != before {
		t.Errorf("err=%v", err)
	}
}

func TestRevisionDetectsChanges(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	_, rev, err := c.LoadWithRevision()
	if err != nil || rev != "" {
		t.Fatalf("missing file: rev %q, %v", rev, err)
	}
	add := func(name string) func(*Config) error {
		return func(cfg *Config) error {
			cfg.Servers = append(cfg.Servers, srv(name, name+".example.com", ""))
			return nil
		}
	}
	if err := c.UpdateIf(rev, add("a")); err != nil { // "" never conflicts
		t.Fatal(err)
	}
	_, rev1, _ := c.LoadWithRevision()
	if rev1 == "" {
		t.Fatal("no revision of an existing file")
	}
	if err := c.UpdateIf(rev1, add("b")); err != nil {
		t.Fatal(err)
	}
	err = c.UpdateIf(rev1, add("c")) // stale
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("stale revision accepted: %v", err)
	}
	if got, _ := c.Load(); len(got.Servers) != 2 {
		t.Errorf("conflicting update was applied: %d servers", len(got.Servers))
	}
	if err.Error() == "" || strings.HasPrefix(err.Error(), "app.") {
		t.Errorf("error text not localized: %q", err)
	}
}

func TestReplaceKeepsBackupsAndPrunesOldOnes(t *testing.T) {
	c, _ := twoServers(t, secrets.NewMemory())
	for i := 1; i <= 6; i++ { // older backups
		write(t, c, fmt.Sprintf("%s2020010%d-120000", backupPrefix, i), "old")
	}
	before := read(t, c, ConfigFile)

	res, err := c.Import(transfer.Bundle{Servers: []transfer.Item{{Name: "N", Host: "n.example.com", User: "u", Port: 22}}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(res.Backup, backupPrefix) || read(t, c, res.Backup) != before {
		t.Fatalf("backup %q does not hold the previous file", res.Backup)
	}
	var baks []string
	ents, _ := os.ReadDir(c.Dir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), backupPrefix) {
			baks = append(baks, e.Name())
		}
	}
	if len(baks) != keepBackups {
		t.Errorf("kept %d backups, want %d: %v", len(baks), keepBackups, baks)
	}
	if _, err := os.Stat(filepath.Join(c.Dir, backupPrefix+"20200101-120000")); err == nil {
		t.Error("the oldest backup was not removed")
	}
	if got, _ := c.Load(); len(got.Servers) != 1 || got.Servers[0].Name != "N" {
		t.Errorf("replace failed: %+v", got.Servers)
	}

	// Merge makes no backup.
	res, err = c.Import(transfer.Bundle{Servers: []transfer.Item{{Name: "M", Host: "m.example.com", User: "u", Port: 22}}}, false)
	if err != nil || res.Backup != "" || res.Added != 1 {
		t.Errorf("merge: %+v %v", res, err)
	}
}

func TestReplaceWithoutFileHasNoBackup(t *testing.T) {
	c := newCat(t, secrets.NewMemory())
	res, err := c.Import(transfer.Bundle{Servers: []transfer.Item{{Name: "N", Host: "n.example.com", User: "u", Port: 22}}}, true)
	if err != nil || res.Backup != "" {
		t.Errorf("%+v %v", res, err)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "out.json")
	for _, body := range []string{"one", "second, longer"} {
		if err := WriteFileAtomic(p, []byte(body)); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != body {
			t.Errorf("got %q", b)
		}
	}
	ents, _ := os.ReadDir(filepath.Dir(p))
	if len(ents) != 1 {
		t.Errorf("temp files left behind: %d entries", len(ents))
	}
}
