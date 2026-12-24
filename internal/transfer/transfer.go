package transfer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/scrypt"

	"jumpossh/internal/config"
)

const (
	formatName    = "jumpossh-export"
	formatVersion = 3 // newest version Import understands

	// plainVersion is written for files without a passphrase; it stays 2 so that older program
	// versions can still read them.
	plainVersion = 2
	// authVersion is the first version whose cipher text authenticates the header (version and
	// KDF parameters); older encrypted files use the constant legacyAAD.
	authVersion = 3
	legacyAAD   = "jumpossh-export/1"

	// MinPassphrase is the shortest passphrase (in characters) Export accepts.
	MinPassphrase = 8

	// MaxFileSize bounds what Import accepts.
	MaxFileSize = 8 << 20

	scryptN, scryptR, scryptP = 1 << 17, 8, 1
	minScryptN                = 1 << 14
	maxScryptN                = 1 << 17 // caps the memory a hostile file can make us use (~128 MB)
	saltLen                   = 16
)

var (
	ErrFormat     = errors.New("not a jumpossh export file")
	ErrPassphrase = errors.New("wrong passphrase or damaged file")
	ErrNeedSecret = errors.New("a passphrase is required to export passwords")
	ErrTooBig     = errors.New("file is too large")
	// ErrWeakPassphrase is returned by Export for a passphrase shorter than MinPassphrase.
	ErrWeakPassphrase = errors.New("passphrase is too short")
)

// TunnelItem is a forwarded port of a server (see catalog.Tunnel).
type TunnelItem struct {
	Name     string `json:"name,omitempty"`
	Type     string `json:"type"`
	BindHost string `json:"bindHost,omitempty"`
	BindPort int    `json:"bindPort"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Auto     bool   `json:"auto,omitempty"`
}

// Item is one server or hop of the export. Groups and routes are referred to by name.
type Item struct {
	Name     string   `json:"name,omitempty"`
	Host     string   `json:"host"`
	User     string   `json:"user"`
	Port     int      `json:"port"`
	Password string   `json:"password,omitempty"`
	Auth     string   `json:"auth,omitempty"`
	KeyPath  string   `json:"keyPath,omitempty"`
	Group    string   `json:"group,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Favorite bool     `json:"favorite,omitempty"`
	Route    string   `json:"route,omitempty"` // route name, "direct" or empty (inherit)
	// Color is the name of the color the server is marked with; Production marks a production server.
	Color      string `json:"color,omitempty"`
	Production bool   `json:"production,omitempty"`
	NoMonitor  bool   `json:"noMonitor,omitempty"`
	// Tunnels are the forwarded ports; hops have none.
	Tunnels []TunnelItem `json:"tunnels,omitempty"`
}

// RouteItem is a named chain of jump hosts.
type RouteItem struct {
	Name string `json:"name"`
	Hops []Item `json:"hops"`
}

// GroupItem is a group with its optional route (name, "direct" or empty).
type GroupItem struct {
	Name       string `json:"name"`
	Route      string `json:"route,omitempty"`
	Color      string `json:"color,omitempty"`
	Production bool   `json:"production,omitempty"`
}

// StepItem is a step of a macro (see catalog.Step).
type StepItem struct {
	Kind    string `json:"kind"`
	Text    string `json:"text,omitempty"`
	Run     bool   `json:"run,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
}

// SnippetItem is a saved command. Servers and groups are referred to by name ("" for one that is gone).
type SnippetItem struct {
	Name    string     `json:"name"`
	Text    string     `json:"text"`
	Tags    []string   `json:"tags,omitempty"`
	Run     bool       `json:"run,omitempty"`
	Confirm bool       `json:"confirm,omitempty"`
	Steps   []StepItem `json:"steps,omitempty"` // a macro; Text is then empty
	Servers []string   `json:"servers,omitempty"`
	Groups  []string   `json:"groups,omitempty"`
}

// Bundle is the exported content.
type Bundle struct {
	// Jumps is the single chain of version 1 files; new files use Routes.
	Jumps        []Item      `json:"jumps,omitempty"`
	Routes       []RouteItem `json:"routes,omitempty"`
	Groups       []GroupItem `json:"groups,omitempty"`
	DefaultRoute string      `json:"defaultRoute,omitempty"`
	Servers      []Item      `json:"servers"`
	// TagColors are the colors of tags: tag -> color name.
	TagColors map[string]string `json:"tagColors,omitempty"`
	Snippets  []SnippetItem     `json:"snippets,omitempty"`
}

// Info describes a file without decrypting it.
type Info struct {
	Encrypted bool
	// Counts are known only for files that are not encrypted.
	Servers, Routes int
}

type envelope struct {
	Format    string `json:"format"`
	Version   int    `json:"version"`
	Encrypted bool   `json:"encrypted"`

	// Plain files.
	Bundle

	// Encrypted files.
	KDF   *kdfParams `json:"kdf,omitempty"`
	Nonce []byte     `json:"nonce,omitempty"`
	Data  []byte     `json:"data,omitempty"`
}

type kdfParams struct {
	Name string `json:"name"`
	N    int    `json:"n"`
	R    int    `json:"r"`
	P    int    `json:"p"`
	Salt []byte `json:"salt"`
}

func (b Bundle) items() []Item {
	out := append([]Item{}, b.Jumps...)
	for _, r := range b.Routes {
		out = append(out, r.Hops...)
	}
	return append(out, b.Servers...)
}

// Export serializes b. An empty passphrase produces a plain file, which must not
// carry passwords; a non-empty one encrypts everything.
func Export(b Bundle, passphrase string) ([]byte, error) {
	if b.Servers == nil {
		b.Servers = []Item{}
	}
	if passphrase == "" {
		for _, it := range b.items() {
			if it.Password != "" {
				return nil, ErrNeedSecret
			}
		}
		return json.MarshalIndent(envelope{Format: formatName, Version: plainVersion, Bundle: b}, "", "  ")
	}
	if utf8.RuneCountInString(passphrase) < MinPassphrase {
		return nil, ErrWeakPassphrase
	}

	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	gcm, err := newGCM(passphrase, salt, scryptN, scryptR, scryptP)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	plain, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	defer wipe(plain)
	kdf := &kdfParams{Name: "scrypt", N: scryptN, R: scryptR, P: scryptP, Salt: salt}
	return json.MarshalIndent(envelope{
		Format: formatName, Version: formatVersion, Encrypted: true,
		KDF:   kdf,
		Nonce: nonce,
		Data:  gcm.Seal(nil, nonce, plain, headerAAD(formatVersion, kdf)),
	}, "", "  ")
}

// headerAAD is the additional data bound to the cipher text. Files before authVersion used a
// constant; later ones cover the version and every KDF parameter, so none can be altered
// (or the file downgraded) without breaking the authentication tag.
func headerAAD(version int, k *kdfParams) []byte {
	if version < authVersion {
		return []byte(legacyAAD)
	}
	head := fmt.Sprintf("%s/%d|%s|%d|%d|%d|", formatName, version, k.Name, k.N, k.R, k.P)
	return append([]byte(head), k.Salt...)
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func parseEnvelope(data []byte) (envelope, error) {
	if len(data) > MaxFileSize {
		return envelope{}, ErrTooBig
	}
	var env envelope
	if err := json.Unmarshal(data, &env); err != nil || env.Format != formatName {
		return envelope{}, ErrFormat
	}
	if env.Version < 1 || env.Version > formatVersion {
		return envelope{}, fmt.Errorf("%w: unsupported version %d", ErrFormat, env.Version)
	}
	return env, nil
}

// Inspect tells whether data is an export file and whether it is encrypted.
func Inspect(data []byte) (Info, error) {
	env, err := parseEnvelope(data)
	if err != nil {
		return Info{}, err
	}
	if env.Encrypted {
		return Info{Encrypted: true}, nil
	}
	routes := len(env.Routes)
	if routes == 0 && len(env.Jumps) > 0 {
		routes = 1
	}
	return Info{Servers: len(env.Servers), Routes: routes}, nil
}

// Import returns the content of an export file; passphrase is used for encrypted ones.
// Every entry is validated, so a damaged or hand-edited file cannot inject bad rows.
func Import(data []byte, passphrase string) (Bundle, error) {
	env, err := parseEnvelope(data)
	if err != nil {
		return Bundle{}, err
	}
	b := env.Bundle
	if env.Encrypted {
		k := env.KDF
		if k == nil || k.Name != "scrypt" || k.R != scryptR || k.P != scryptP ||
			k.N < minScryptN || k.N > maxScryptN || k.N&(k.N-1) != 0 || len(k.Salt) < 8 || len(k.Salt) > 64 {
			return Bundle{}, ErrFormat
		}
		gcm, err := newGCM(passphrase, k.Salt, k.N, k.R, k.P)
		if err != nil {
			return Bundle{}, err
		}
		if len(env.Nonce) != gcm.NonceSize() {
			return Bundle{}, ErrFormat
		}
		plain, err := gcm.Open(nil, env.Nonce, env.Data, headerAAD(env.Version, k))
		if err != nil {
			return Bundle{}, ErrPassphrase
		}
		defer wipe(plain)
		b = Bundle{}
		if err := json.Unmarshal(plain, &b); err != nil {
			return Bundle{}, ErrFormat
		}
	}
	if err := validate(b); err != nil {
		return Bundle{}, err
	}
	return b, nil
}

func hasControl(s string) bool { return strings.IndexFunc(s, unicode.IsControl) >= 0 }

func validateName(what string, i int, name string) error {
	if strings.TrimSpace(name) == "" || hasControl(name) {
		return fmt.Errorf("%s[%d]: invalid name", what, i+1)
	}
	return nil
}

func validateEndpoint(what string, i int, it Item) error {
	for _, err := range []error{config.ValidateHost(it.Host), config.ValidateUser(it.User), config.ValidatePort(it.Port)} {
		if err != nil {
			return fmt.Errorf("%s[%d]: %w", what, i+1, err)
		}
	}
	if strings.ContainsAny(it.Password, "\r\n") {
		return fmt.Errorf("%s[%d]: password contains a line break", what, i+1)
	}
	switch it.Auth {
	case "", "auto", "password", "key":
	default:
		return fmt.Errorf("%s[%d]: unknown authentication mode", what, i+1)
	}
	if hasControl(it.KeyPath) {
		return fmt.Errorf("%s[%d]: invalid key path", what, i+1)
	}
	return nil
}

func validate(b Bundle) error {
	for i, it := range b.Jumps {
		if err := validateEndpoint("jumps", i, it); err != nil {
			return err
		}
	}
	for i, r := range b.Routes {
		if err := validateName("routes", i, r.Name); err != nil {
			return err
		}
		for j, h := range r.Hops {
			if err := validateEndpoint("routes["+r.Name+"].hops", j, h); err != nil {
				return err
			}
		}
	}
	for i, g := range b.Groups {
		if err := validateName("groups", i, g.Name); err != nil {
			return err
		}
		if hasControl(g.Color) {
			return fmt.Errorf("groups[%d]: invalid color", i+1)
		}
	}
	for tag, color := range b.TagColors {
		if hasControl(tag) || hasControl(color) {
			return errors.New("tagColors: invalid entry")
		}
	}
	for i, s := range b.Snippets {
		if err := validateName("snippets", i, s.Name); err != nil {
			return err
		}
		// Unseen keys (an escape sequence, Ctrl+C) have no place in a text that is typed into a terminal.
		if (strings.TrimSpace(s.Text) == "" && len(s.Steps) == 0) || strings.IndexFunc(s.Text, func(r rune) bool { return unicode.IsControl(r) && !strings.ContainsRune("\r\n\t", r) }) >= 0 {
			return fmt.Errorf("snippets[%d]: invalid text", i+1)
		}
		for j, st := range s.Steps {
			if hasControl(st.Text) || hasControl(st.Kind) {
				return fmt.Errorf("snippets[%d].steps[%d]: invalid text", i+1, j+1)
			}
		}
		for _, list := range [][]string{s.Tags, s.Servers, s.Groups} {
			for _, x := range list {
				if hasControl(x) {
					return fmt.Errorf("snippets[%d]: invalid entry", i+1)
				}
			}
		}
	}
	for i, it := range b.Servers {
		for j, t := range it.Tunnels {
			if hasControl(t.Name) || hasControl(t.BindHost) || hasControl(t.Host) {
				return fmt.Errorf("servers[%d].tunnels[%d]: invalid text", i+1, j+1)
			}
		}
		if err := validateName("servers", i, it.Name); err != nil {
			return err
		}
		if err := validateEndpoint("servers", i, it); err != nil {
			return err
		}
		for _, t := range it.Tags {
			if hasControl(t) {
				return fmt.Errorf("servers[%d]: invalid tag", i+1)
			}
		}
		if hasControl(it.Color) {
			return fmt.Errorf("servers[%d]: invalid color", i+1)
		}
	}
	return nil
}

func newGCM(passphrase string, salt []byte, n, r, p int) (cipher.AEAD, error) {
	key, err := scrypt.Key([]byte(passphrase), salt, n, r, p, 32)
	if err != nil {
		return nil, err
	}
	defer wipe(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
