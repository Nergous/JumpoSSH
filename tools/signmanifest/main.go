// Command signmanifest makes and uses the ed25519 key that signs the update manifest.
//
//	signmanifest keygen -out <dir>          writes update-private.key and update-public.key (base64)
//	signmanifest sign -key <private> -in latest.json   writes latest.json.sig (base64 of the signature)
//
// The public key goes into the program at build time (-X jumpossh/internal/app.updatePublicKey=<base64>);
// the private key stays with the publisher and must never be committed.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	privateName = "update-private.key"
	publicName  = "update-public.key"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "signmanifest:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: signmanifest keygen -out <dir> | sign -key <private-key-file> -in <manifest>")
	}
	switch args[0] {
	case "keygen":
		fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
		dir := fs.String("out", ".", "folder for the key files")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return keygen(*dir, out)
	case "sign":
		fs := flag.NewFlagSet("sign", flag.ContinueOnError)
		key := fs.String("key", "", "private key file")
		in := fs.String("in", "", "manifest to sign")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *key == "" || *in == "" {
			return errors.New("sign needs -key and -in")
		}
		return sign(*key, *in, out)
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func keygen(dir string, out io.Writer) error {
	priv := filepath.Join(dir, privateName)
	pub := filepath.Join(dir, publicName)
	for _, p := range []string{priv, pub} {
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("%s already exists: refusing to overwrite a key", p)
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	pk, sk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(priv, []byte(base64.StdEncoding.EncodeToString(sk)+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(pub, []byte(base64.StdEncoding.EncodeToString(pk)+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "private key: %s (keep it secret, never commit it)\npublic key:  %s\n", priv, pub)
	return nil
}

// readPrivate reads a base64 private key: the 64-byte form or the 32-byte seed.
func readPrivate(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		return nil, fmt.Errorf("%s is not base64: %w", path, err)
	}
	switch len(b) {
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(b), nil
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(b), nil
	}
	return nil, fmt.Errorf("%s is not an ed25519 private key", path)
}

func sign(keyPath, in string, out io.Writer) error {
	sk, err := readPrivate(keyPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(sk, data)) + "\n"
	dst := in + ".sig"
	if err := os.WriteFile(dst, []byte(sig), 0o644); err != nil {
		return err
	}
	fmt.Fprintln(out, "wrote", dst)
	return nil
}
