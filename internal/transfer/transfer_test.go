package transfer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/crypto/scrypt"
)

var sample = Bundle{
	Routes:       []RouteItem{{Name: "Бастион", Hops: []Item{{Host: "10.0.0.1", User: "ju", Port: 2201, Password: "jp;1"}}}},
	Groups:       []GroupItem{{Name: "Прод", Route: "Бастион"}},
	DefaultRoute: "Бастион",
	Servers: []Item{{
		Name: "Веб-сервер", Host: "web.example.com", User: "admin", Port: 22, Password: "пароль",
		Group: "Прод", Tags: []string{"web", "nginx"}, Favorite: true, Route: "direct", Auth: "key", KeyPath: "~/.ssh/id_work",
	}},
}

func TestEncryptedRoundTripHidesPasswords(t *testing.T) {
	data, err := Export(sample, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"jp;1", "пароль", "web.example.com", "admin", "Бастион"} {
		if strings.Contains(string(data), leak) {
			t.Errorf("encrypted file leaks %q", leak)
		}
	}
	info, err := Inspect(data)
	if err != nil || !info.Encrypted {
		t.Fatalf("inspect: %+v %v", info, err)
	}
	got, err := Import(data, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, sample) {
		t.Errorf("round trip changed data:\n%+v\n%+v", got, sample)
	}
}

func TestWrongPassphraseAndTampering(t *testing.T) {
	data, _ := Export(sample, "right-pass")
	if _, err := Import(data, "wrong-pass"); !errors.Is(err, ErrPassphrase) {
		t.Errorf("wrong passphrase: %v", err)
	}
	var env map[string]any
	_ = json.Unmarshal(data, &env)
	env["data"] = "AAAA" + env["data"].(string)[4:]
	bad, _ := json.Marshal(env)
	if _, err := Import(bad, "right-pass"); err == nil {
		t.Error("tampered data accepted")
	}
}

func TestPlainExportHasNoPasswordsAndRefusesThem(t *testing.T) {
	if _, err := Export(sample, ""); !errors.Is(err, ErrNeedSecret) {
		t.Errorf("passwords in a plain file: %v", err)
	}
	clean := Bundle{Servers: []Item{{Name: "A", Host: "a.example.com", User: "u", Port: 22}}}
	data, err := Export(clean, "")
	if err != nil {
		t.Fatal(err)
	}
	info, err := Inspect(data)
	if err != nil || info.Encrypted || info.Servers != 1 || info.Routes != 0 {
		t.Errorf("inspect: %+v %v", info, err)
	}
	got, err := Import(data, "")
	if err != nil || len(got.Servers) != 1 {
		t.Errorf("import: %+v %v", got, err)
	}
}

func TestVersion1FilesStillImport(t *testing.T) {
	body := `{"format":"jumpossh-export","version":1,"jumps":[{"host":"j.example.com","user":"u","port":22}],"servers":[{"name":"x","host":"h.example.com","user":"u","port":22}]}`
	b, err := Import([]byte(body), "")
	if err != nil || len(b.Jumps) != 1 || len(b.Servers) != 1 {
		t.Fatalf("%+v %v", b, err)
	}
	if info, _ := Inspect([]byte(body)); info.Routes != 1 || info.Servers != 1 {
		t.Errorf("%+v", info)
	}
}

func TestImportRejectsBadInput(t *testing.T) {
	const head = `{"format":"jumpossh-export","version":2,`
	cases := map[string]string{
		"not json":        `hello`,
		"other json":      `{"format":"other","version":1}`,
		"future version":  `{"format":"jumpossh-export","version":99}`,
		"invalid entry":   head + `"servers":[{"name":"x","host":"bad host!","user":"u","port":22}]}`,
		"bad port":        head + `"servers":[{"name":"x","host":"h.example.com","user":"u","port":0}]}`,
		"empty name":      head + `"servers":[{"name":" ","host":"h.example.com","user":"u","port":22}]}`,
		"control in name": head + `"servers":[{"name":"a\nb","host":"h.example.com","user":"u","port":22}]}`,
		"bad auth":        head + `"servers":[{"name":"x","host":"h.example.com","user":"u","port":22,"auth":"magic"}]}`,
		"bad hop":         head + `"routes":[{"name":"r","hops":[{"host":"","user":"u","port":22}]}],"servers":[]}`,
		"hostile kdf":     `{"format":"jumpossh-export","version":2,"encrypted":true,"kdf":{"name":"scrypt","n":1073741824,"r":8,"p":1,"salt":"AAAAAAAAAAAAAAAA"},"nonce":"AAAAAAAAAAAAAAAA","data":"AAAA"}`,
		"missing kdf":     `{"format":"jumpossh-export","version":2,"encrypted":true}`,
		"newline in pass": head + `"servers":[{"name":"x","host":"h.example.com","user":"u","port":22,"password":"a\nb"}]}`,
	}
	for name, body := range cases {
		if _, err := Import([]byte(body), "x"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Inspect([]byte(strings.Repeat("a", MaxFileSize+1))); !errors.Is(err, ErrTooBig) {
		t.Errorf("size limit: %v", err)
	}
}

// legacyExport reproduces the writer of the previous release: format version 2 and the constant
// additional data "jumpossh-export/1", with the KDF parameters unauthenticated.
func legacyExport(t *testing.T, b Bundle, passphrase string, n int) []byte {
	t.Helper()
	salt := make([]byte, saltLen)
	nonce := make([]byte, 12)
	_, _ = rand.Read(salt)
	_, _ = rand.Read(nonce)
	key, err := scrypt.Key([]byte(passphrase), salt, n, 8, 1, 32)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	plain, _ := json.Marshal(b)
	out, err := json.MarshalIndent(envelope{
		Format: "jumpossh-export", Version: 2, Encrypted: true,
		KDF:   &kdfParams{Name: "scrypt", N: n, R: 8, P: 1, Salt: salt},
		Nonce: nonce,
		Data:  gcm.Seal(nil, nonce, plain, []byte("jumpossh-export/1")),
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLegacyEncryptedFileStillImports(t *testing.T) {
	data := legacyExport(t, sample, "correct horse", scryptN)
	got, err := Import(data, "correct horse")
	if err != nil {
		t.Fatalf("legacy file: %v", err)
	}
	if !reflect.DeepEqual(got, sample) {
		t.Errorf("legacy round trip changed data:\n%+v\n%+v", got, sample)
	}
	if _, err := Import(data, "wrong horse!"); !errors.Is(err, ErrPassphrase) {
		t.Errorf("legacy wrong passphrase: %v", err)
	}
}

func TestNewExportUsesAuthenticatedHeader(t *testing.T) {
	data, err := Export(sample, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatal(err)
	}
	if env.Version != formatVersion || env.Version < authVersion {
		t.Fatalf("version %d", env.Version)
	}
	mutate := func(f func(e *envelope)) []byte {
		e := env
		k := *env.KDF
		e.KDF = &k
		e.KDF.Salt = append([]byte{}, k.Salt...)
		f(&e)
		out, _ := json.Marshal(e)
		return out
	}
	cases := map[string][]byte{
		// Downgrading the version must not fall back to the unauthenticated legacy data.
		"downgrade": mutate(func(e *envelope) { e.Version = 2 }),
		"salt":      mutate(func(e *envelope) { e.KDF.Salt[0] ^= 1 }),
		"n":         mutate(func(e *envelope) { e.KDF.N = minScryptN }),
	}
	for name, bad := range cases {
		if _, err := Import(bad, "correct horse"); err == nil {
			t.Errorf("%s: tampered header accepted", name)
		}
	}
}

func TestWeakPassphraseRejected(t *testing.T) {
	if _, err := Export(sample, "1234567"); !errors.Is(err, ErrWeakPassphrase) {
		t.Errorf("7 chars: %v", err)
	}
	// Characters, not bytes: eight Cyrillic letters are enough.
	clean := Bundle{Servers: []Item{{Name: "A", Host: "a.example.com", User: "u", Port: 22}}}
	if _, err := Export(clean, "парольно"); err != nil {
		t.Errorf("8 runes: %v", err)
	}
	if _, err := Export(clean, "парол"); !errors.Is(err, ErrWeakPassphrase) {
		t.Errorf("5 runes: %v", err)
	}
	if _, err := Export(clean, ""); err != nil {
		t.Errorf("plain export: %v", err)
	}
}
