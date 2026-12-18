package app

import "testing"

func TestEditorSetting(t *testing.T) {
	a, _ := testApp(t) // temporary folder and in-memory secrets
	if got := a.sf.Editor(); got != "" {
		t.Fatalf("no editor chosen: got %q", got)
	}
	if err := a.SaveSettings(SettingsView{CheckUpdates: true, Editor: "  C:\\Tools\\edit.exe "}); err != nil {
		t.Fatal(err)
	}
	if got := a.sf.Editor(); got != `C:\Tools\edit.exe` {
		t.Errorf("the chosen editor is not used by the file manager: %q", got)
	}
	if got := a.Servers().Settings.Editor; got != `C:\Tools\edit.exe` {
		t.Errorf("the interface is not told the editor: %q", got)
	}
	if err := a.SaveSettings(SettingsView{CheckUpdates: true, Editor: "bad\x00name"}); err == nil {
		t.Error("an editor path with control characters must be refused")
	}
	if err := a.SaveSettings(SettingsView{CheckUpdates: true}); err != nil {
		t.Fatal(err)
	}
	if got := a.sf.Editor(); got != "" {
		t.Errorf("after clearing: got %q, want the system's choice", got)
	}
}
