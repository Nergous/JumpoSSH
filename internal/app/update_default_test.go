package app

import (
	"net/url"
	"testing"
)

func TestDefaultUpdateAddress(t *testing.T) {
	u, err := url.Parse(defaultUpdateURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path == "" {
		t.Fatalf("the built-in update address must be a complete https URL, got %q (%v)", defaultUpdateURL, err)
	}

	a, _ := testApp(t) // temporary folder and in-memory secrets: nothing of the real installation is touched
	if got := a.updateURL(); got != defaultUpdateURL {
		t.Errorf("no own address set: got %q, want the built-in one", got)
	}
	if got := a.Servers().Settings.DefaultUpdateURL; got != defaultUpdateURL {
		t.Errorf("the interface is not told the built-in address: %q", got)
	}

	// An own address wins; clearing it brings the built-in one back.
	if err := a.SaveSettings(SettingsView{CheckUpdates: true, UpdateURL: "https://mirror.example.com/latest.json"}); err != nil {
		t.Fatal(err)
	}
	if got := a.updateURL(); got != "https://mirror.example.com/latest.json" {
		t.Errorf("own address ignored: %q", got)
	}
	if err := a.SaveSettings(SettingsView{CheckUpdates: true}); err != nil {
		t.Fatal(err)
	}
	if got := a.updateURL(); got != defaultUpdateURL {
		t.Errorf("after clearing: got %q, want the built-in one", got)
	}
}
