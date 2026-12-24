package windowapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowEffectIsKeptForTheNextStart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	s := &Service{effects: Effects{Dir: dir, Supported: true}}
	if err := s.SetWindowEffect("glass"); err == nil {
		t.Error("an unknown effect was accepted")
	}
	if err := s.SetWindowEffect(EffectMica); err != nil {
		t.Fatal(err)
	}
	if v := s.WindowEffect(); v != (EffectView{Supported: true, Chosen: EffectMica}) {
		t.Errorf("got %+v", v)
	}
	for range 2 { // turning it off twice is fine
		if err := s.SetWindowEffect(""); err != nil {
			t.Fatal(err)
		}
	}
	for _, text := range []string{"", "{", `{"effect":"glass"}`} {
		if err := os.WriteFile(filepath.Join(dir, effectFile), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if e := LoadEffect(dir); e != "" {
			t.Errorf("%q gave %q", text, e)
		}
	}
}
