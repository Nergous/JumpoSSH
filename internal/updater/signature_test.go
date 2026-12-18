package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func keys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func sign(priv ed25519.PrivateKey, body string) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte(body))) + "\n"
}

// signedServer serves the manifest on /latest.json and sig on /latest.json.sig (404 when nil).
func signedServer(t *testing.T, manifestBody string, sig *string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			w.Write([]byte(manifestBody))
		case "/latest.json.sig":
			if sig == nil {
				http.NotFound(w, r)
				return
			}
			w.Write([]byte(*sig))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/latest.json"
}

func TestSignedManifestAccepted(t *testing.T) {
	pub, priv := keys(t)
	body := goodManifest("1.2.0", "http://h/a", sum([]byte("x")))
	sig := sign(priv, body)
	o := testOpts()
	o.PublicKey = pub
	u, err := Check(context.Background(), signedServer(t, body, &sig), "1.0.0", o)
	if err != nil || u == nil || u.Version != "1.2.0" {
		t.Fatalf("%+v %v", u, err)
	}
}

func TestSignedManifestRejected(t *testing.T) {
	pub, priv := keys(t)
	_, otherPriv := keys(t)
	body := goodManifest("1.2.0", "http://h/a", sum([]byte("x")))
	tampered := goodManifest("9.9.9", "http://evil/a", sum([]byte("y")))
	good := sign(priv, body)
	garbage := "not base64 !!"
	short := base64.StdEncoding.EncodeToString([]byte("short"))

	cases := map[string]struct {
		body string
		sig  *string
	}{
		"missing":          {body, nil},
		"other key":        {body, ptr(sign(otherPriv, body))},
		"tampered body":    {tampered, &good}, // the signature is of the original manifest
		"signature of 1st": {body + " ", &good},
		"garbage":          {body, &garbage},
		"short":            {body, &short},
		"empty":            {body, ptr("")},
	}
	for name, c := range cases {
		o := testOpts()
		o.PublicKey = pub
		u, err := Check(context.Background(), signedServer(t, c.body, c.sig), "1.0.0", o)
		if !errors.Is(err, ErrSignature) || u != nil {
			t.Errorf("%s: got %+v, %v; want ErrSignature", name, u, err)
		}
	}
}

func ptr(s string) *string { return &s }

func TestUnsignedManifestWithoutKeyStillWorks(t *testing.T) {
	body := goodManifest("1.2.0", "http://h/a", sum([]byte("x")))
	u, err := Check(context.Background(), signedServer(t, body, nil), "1.0.0", testOpts())
	if err != nil || u == nil {
		t.Fatalf("%+v %v", u, err)
	}
}

func TestBadPublicKeyRejectsEverything(t *testing.T) {
	_, priv := keys(t)
	body := goodManifest("1.2.0", "http://h/a", sum([]byte("x")))
	sig := sign(priv, body)
	o := testOpts()
	o.PublicKey = ed25519.PublicKey("too short")
	if _, err := Check(context.Background(), signedServer(t, body, &sig), "1.0.0", o); !errors.Is(err, ErrSignature) {
		t.Errorf("got %v", err)
	}
}

func TestSignatureURLKeepsQuery(t *testing.T) {
	got, err := signatureURL("https://h.example/dir/latest.json?token=1")
	if err != nil || got != "https://h.example/dir/latest.json.sig?token=1" {
		t.Errorf("%q %v", got, err)
	}
}

// Download refuses an Update that did not pass a signed Check when a key is configured.
func TestDownloadNeedsVerifiedUpdateWhenKeySet(t *testing.T) {
	pub, priv := keys(t)
	data := []byte("payload")
	dl := dataServer(t, data)
	body := goodManifest("1.2.0", dl.URL, sum(data))
	sig := sign(priv, body)
	o := testOpts()
	o.PublicKey = pub

	forged := updateFor(t, dl.URL, data)
	if _, err := Download(context.Background(), forged, t.TempDir(), false, o, nil); !errors.Is(err, ErrSignature) {
		t.Fatalf("forged update accepted: %v", err)
	}
	u, err := Check(context.Background(), signedServer(t, body, &sig), "1.0.0", o)
	if err != nil || u == nil {
		t.Fatal(err)
	}
	if _, err := Download(context.Background(), u, t.TempDir(), false, o, nil); err != nil {
		t.Fatalf("verified update refused: %v", err)
	}
}

func TestVerifyFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(p, sum([]byte("data"))); err != nil {
		t.Errorf("good file: %v", err)
	}
	if err := VerifyFile(p, strings.ToUpper(sum([]byte("data")))); err != nil {
		t.Errorf("upper case hex: %v", err)
	}
	if err := VerifyFile(p, sum([]byte("other"))); !errors.Is(err, ErrChecksum) {
		t.Errorf("wrong sum: %v", err)
	}
	if err := VerifyFile(p, "abc"); !errors.Is(err, ErrBadManifest) {
		t.Errorf("bad sum: %v", err)
	}
	if err := os.WriteFile(p, []byte("swapped"), 0o600); err != nil { // changed after the download
		t.Fatal(err)
	}
	if err := VerifyFile(p, sum([]byte("data"))); !errors.Is(err, ErrChecksum) {
		t.Errorf("tampered file accepted: %v", err)
	}
	if err := VerifyFile(filepath.Join(filepath.Dir(p), "missing"), sum(nil)); err == nil {
		t.Error("missing file accepted")
	}
}

func TestDownloadDirIsPrivateAndNotTemp(t *testing.T) {
	cache := t.TempDir()
	for _, k := range []string{"XDG_CACHE_HOME", "LocalAppData", "HOME", "USERPROFILE"} {
		t.Setenv(k, cache)
	}
	dir, err := DownloadDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dir, cache) || filepath.Base(dir) != "update" {
		t.Errorf("dir %q", dir)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("%v", err)
	}
}
