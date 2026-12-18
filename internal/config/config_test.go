package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseServers(t *testing.T) {
	in := "\uFEFF# comment\r\n\r\nWeb;10.0.0.1;admin;22;pa;ss ;word \r\nDB;db.example.com;root;2222\r\nNo pass;::1;u;22;\r\n"
	got, err := Parse(strings.NewReader(in), "servers.txt", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3 entries, got %d", len(got))
	}
	if got[0].Password != "pa;ss ;word " || got[0].Name != "Web" || got[0].Line != 3 {
		t.Errorf("entry 0: %+v", got[0])
	}
	if got[1].Password != "" || got[1].Port != 2222 {
		t.Errorf("entry 1: %+v", got[1])
	}
	if got[2].Host != "::1" || got[2].Password != "" {
		t.Errorf("entry 2: %+v", got[2])
	}
}

func TestParseJumps(t *testing.T) {
	got, err := Parse(strings.NewReader("jump.example.com;user1;22;Secret!\n"), "jumps.txt", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Host != "jump.example.com" || got[0].Name != "jump.example.com" || got[0].Password != "Secret!" {
		t.Errorf("%+v", got)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"few fields":  "a;b;c",
		"empty field": "a;;u;22",
		"bad port":    "a;h;u;70000",
		"port text":   "a;h;u;ssh",
		"bad host":    "a;http://h;u;22",
		"bad user":    "a;h;-u;22",
	}
	for name, in := range cases {
		if _, err := Parse(strings.NewReader(in), "servers.txt", true); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestWriteRoundTripKeepsHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "servers.txt")
	if err := os.WriteFile(path, []byte("# my notes\n# keep me\nold;h;u;22;x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	in := []Entry{
		{Name: "Web", Host: "10.0.0.1", User: "admin", Port: 22, Password: " a;b\"$! "},
		{Name: "Без пароля", Host: "db.example.com", User: "root", Port: 2222},
	}
	if err := WriteFile(path, in, true, "# default\n"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.HasPrefix(string(data), "# my notes\n# keep me\n") || strings.Contains(string(data), "old;") {
		t.Fatalf("header must be kept, old rows dropped:\n%s", data)
	}
	got, err := ParseFile(path, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Password != in[0].Password || got[1].Name != "Без пароля" || got[1].Password != "" {
		t.Errorf("round trip mismatch: %+v", got)
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp"))
	if len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}

func TestWriteRejectsInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "servers.txt")
	bad := [][]Entry{
		{{Name: "a;b", Host: "h", User: "u", Port: 22}},
		{{Name: "", Host: "h", User: "u", Port: 22}},
		{{Name: "a", Host: "h", User: "u", Port: 0}},
		{{Name: "a", Host: "h", User: "u", Port: 22, Password: "x\ny"}},
	}
	for i, e := range bad {
		if err := WriteFile(path, e, true, ""); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("nothing must be written on validation error")
	}
}

func TestWriteDefaultHeaderWhenNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jumps.txt")
	if err := WriteFile(path, []Entry{{Host: "j", User: "u", Port: 22}}, false, "# jumps\n"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "# jumps\nj;u;22\n" {
		t.Errorf("%q", data)
	}
}
