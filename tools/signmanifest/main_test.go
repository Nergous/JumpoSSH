package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeygenAndSign(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := run([]string{"keygen", "-out", dir}, &out); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"keygen", "-out", dir}, &out); err == nil {
		t.Fatal("a second keygen must not overwrite the keys")
	}
	manifest := filepath.Join(dir, "latest.json")
	body := []byte(`{"version":"1.2.3"}`)
	if err := os.WriteFile(manifest, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sign", "-key", filepath.Join(dir, privateName), "-in", manifest}, &out); err != nil {
		t.Fatal(err)
	}

	pubRaw, _ := os.ReadFile(filepath.Join(dir, publicName))
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(pubRaw)))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("public key: %v", err)
	}
	sigRaw, err := os.ReadFile(manifest + ".sig")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigRaw)))
	if err != nil || !ed25519.Verify(pub, body, sig) {
		t.Fatalf("signature does not verify: %v", err)
	}
	if ed25519.Verify(pub, append(body, ' '), sig) {
		t.Error("signature valid for another content")
	}
}

func TestBadArguments(t *testing.T) {
	var out bytes.Buffer
	for _, args := range [][]string{nil, {"nope"}, {"sign"}, {"sign", "-key", "x"}, {"sign", "-key", filepath.Join(t.TempDir(), "no"), "-in", "x"}} {
		if err := run(args, &out); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}
