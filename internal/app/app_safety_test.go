package app

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jumpossh/internal/catalog"
	"jumpossh/internal/sshconfig"
	"jumpossh/internal/transfer"
)

func TestPasswordsSurviveAnUnreadableStore(t *testing.T) {
	a, st := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "secret")}}); err != nil {
		t.Fatal(err)
	}
	id := a.Servers().Servers[0].ID

	// A new process whose credential store cannot be read.
	b := newApp(a.dir, st)
	st.FailGet = errors.New("keyring locked")
	if err := b.SetFavorite(id, true); err != nil {
		t.Fatal(err)
	}
	ed, err := b.EditableConfig()
	if err != nil {
		t.Fatal(err)
	}
	ed.Servers[0].Name = "Renamed" // PasswordAction stays "keep"
	if err := b.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if err := b.SaveSettings(SettingsView{CheckUpdates: true}); err != nil {
		t.Fatal(err)
	}
	st.FailGet = nil
	c := newApp(a.dir, st)
	if pw, _ := c.RevealPassword(id); pw != "secret" {
		t.Fatalf("password lost: %q", pw)
	}
	if ov := c.Servers(); !ov.Servers[0].Favorite || ov.Servers[0].Name != "Renamed" {
		t.Errorf("%+v", ov.Servers[0])
	}

	// An explicit clear still works.
	ed, _ = c.EditableConfig()
	ed.Servers[0].PasswordAction = pwClear
	if err := c.SaveConfig(ed); err != nil {
		t.Fatal(err)
	}
	if pw, _ := newApp(a.dir, st).RevealPassword(id); pw != "" {
		t.Errorf("password not cleared: %q", pw)
	}
}

func TestSaveConfigDetectsChangedList(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("A", "a.example.com", "")}}); err != nil {
		t.Fatal(err)
	}
	ed, _ := a.EditableConfig()
	if ed.Revision == "" {
		t.Fatal("no revision")
	}
	stale := ed
	if err := a.SetFavorite(ed.Servers[0].ID, true); err != nil { // changed elsewhere
		t.Fatal(err)
	}
	err := a.SaveConfig(stale)
	if !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("stale editor accepted: %v", err)
	}
	if strings.HasPrefix(err.Error(), "app.") {
		t.Errorf("not localized: %q", err)
	}
	fresh, _ := a.EditableConfig()
	if err := a.SaveConfig(fresh); err != nil {
		t.Fatalf("fresh editor refused: %v", err)
	}
	fresh.Revision = ""
	if err := a.SaveConfig(fresh); err != nil {
		t.Errorf("empty revision must skip the check: %v", err)
	}
}

func TestOverviewStorageReason(t *testing.T) {
	a, _ := testApp(t)
	if ov := a.Servers(); ov.Storage != "system" || ov.StorageReason != "" || ov.StorageError != "" {
		t.Errorf("%+v", ov)
	}
	a.cat.Secrets = nil
	t.Setenv("JUMPOSSH_NO_KEYRING", "1")
	if ov := a.Servers(); ov.Storage != "file" || ov.StorageReason != "env" {
		t.Errorf("%+v", ov)
	}
	t.Setenv("JUMPOSSH_NO_KEYRING", "")
	a.storageErr = "no secret service"
	if ov := a.Servers(); ov.StorageReason != "unavailable" || ov.StorageError != "no secret service" {
		t.Errorf("%+v", ov)
	}
}

func TestReplaceImportReturnsBackup(t *testing.T) {
	a, _ := testApp(t)
	if err := a.SaveConfig(EditableConfig{Servers: []ServerDTO{server("Old", "old.example.com", "")}}); err != nil {
		t.Fatal(err)
	}
	data, _ := transfer.Export(transfer.Bundle{Servers: []transfer.Item{{Name: "New", Host: "new.example.com", User: "u", Port: 22}}}, "")
	if _, err := a.setImport(data); err != nil {
		t.Fatal(err)
	}
	res, err := a.ImportApply("", "replace")
	if err != nil || res.Backup == "" {
		t.Fatalf("%+v %v", res, err)
	}
	b, err := os.ReadFile(filepath.Join(a.dir, res.Backup))
	if err != nil || !strings.Contains(string(b), "old.example.com") {
		t.Errorf("backup does not hold the old list: %v", err)
	}
}

func TestImportSshConfig(t *testing.T) {
	a, _ := testApp(t)
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config")
	body := "Host bastion\n  HostName b.example.com\n  User ops\nHost web\n  HostName w.example.com\n  ProxyJump bastion\nHost cmd\n  HostName c.example.com\n  ProxyCommand nc %h %p\n"
	if err := os.WriteFile(cfgPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := a.importSshConfigFile(cfgPath, sshconfig.Options{Home: dir, User: "me"})
	if err != nil {
		t.Fatal(err)
	}
	if info.Servers != 3 || info.Routes != 1 || info.Warnings != 1 || info.Path != cfgPath || info.Encrypted {
		t.Fatalf("%+v", info)
	}
	res, err := a.ImportApply("", "merge")
	if err != nil || res.Added != 3 || res.RoutesAdded != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	ov := a.Servers()
	for _, s := range ov.Servers {
		if s.Name == "web" && s.RouteName != "via bastion" {
			t.Errorf("web route %q", s.RouteName)
		}
	}

	empty := filepath.Join(dir, "empty")
	_ = os.WriteFile(empty, []byte("# nothing\n"), 0o600)
	if _, err := a.importSshConfigFile(empty, sshconfig.Options{Home: dir}); err == nil {
		t.Error("a file without hosts must be an error")
	}
	if _, err := a.importSshConfigFile(filepath.Join(dir, "missing"), sshconfig.Options{Home: dir}); err == nil {
		t.Error("a missing file must be an error")
	}
}

func TestNoUpdateMessageIsLocalized(t *testing.T) {
	a, _ := testApp(t)
	err := a.InstallUpdate(false)
	if err == nil || err.Error() == "no update to install" || strings.HasPrefix(err.Error(), "app.") {
		t.Errorf("%v", err)
	}
}

func TestUpdateOptionsKey(t *testing.T) {
	old := updatePublicKey
	defer func() { updatePublicKey = old }()
	updatePublicKey = ""
	if o, err := updateOptions(); err != nil || o.PublicKey != nil {
		t.Errorf("%+v %v", o, err)
	}
	updatePublicKey = "AAAA"
	if _, err := updateOptions(); err == nil {
		t.Error("a broken key must disable updates, not fall back to unsigned")
	}
	updatePublicKey = "MCowBQYDK2VwAyEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	if _, err := updateOptions(); err == nil {
		t.Error("a key of the wrong length accepted")
	}
	k := make([]byte, 32)
	updatePublicKey = base64.StdEncoding.EncodeToString(k)
	if o, err := updateOptions(); err != nil || len(o.PublicKey) != 32 {
		t.Errorf("%+v %v", o, err)
	}
}
