package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	defaultMaxSize  = 300 << 20
	maxManifestSize = 1 << 20
	maxRedirects    = 5
	checkTimeout    = 30 * time.Second
	stallTimeout    = 60 * time.Second
	userAgent       = "jumpossh-updater"
)

// Errors returned (possibly wrapped; use errors.Is).
var (
	ErrNoAsset        error = &msgError{"upd.no_asset"}
	ErrBadManifest    error = &msgError{"upd.bad_manifest"}
	ErrChecksum       error = &msgError{"upd.checksum"}
	ErrNeedsInstaller error = &msgError{"upd.needs_installer"}
	ErrInsecure       error = &msgError{"upd.insecure"}
	ErrTooLarge       error = &msgError{"upd.too_large"}
	ErrHTTPStatus     error = &msgError{"upd.http_status"}
	ErrRedirects      error = &msgError{"upd.redirects"}
	// ErrStalled: the server sent nothing for Options.StallTimeout.
	ErrStalled error = &msgError{"upd.stalled"}
	// ErrSignature: the manifest has no valid signature of the configured key.
	ErrSignature error = &msgError{"upd.signature"}
)

// maxSignatureSize bounds the .sig file (a base64 ed25519 signature is 88 characters).
const maxSignatureSize = 4 << 10

// Options tunes Check and Download. The zero value is the production configuration.
type Options struct {
	HTTPClient    *http.Client // default: a plain client (the caller's context bounds requests)
	AllowInsecure bool         // tests only: allow http:// URLs and redirects to them
	MaxSize       int64        // download size cap in bytes; default 300 MiB
	Platform      string       // manifest asset key; default runtime.GOOS+"-"+runtime.GOARCH
	// StallTimeout ends a download that receives nothing for so long (the user cannot cancel it); default 60 s.
	StallTimeout time.Duration
	// PublicKey, when set, makes a valid ed25519 signature of the manifest mandatory: the
	// signature is fetched from <manifest URL>.sig (base64) and checked over the exact bytes
	// of the manifest. A missing or wrong signature is ErrSignature.
	PublicKey ed25519.PublicKey
}

// Update describes a newer release for the current platform.
type Update struct {
	Version         string
	Notes           string
	URL             string // portable executable
	SHA256          string
	InstallerURL    string // optional setup program (Windows)
	InstallerSHA256 string

	// verified is set by Check once the manifest passed the signature check.
	verified bool
}

type manifest struct {
	Version string           `json:"version"`
	Notes   string           `json:"notes"`
	Assets  map[string]asset `json:"assets"`
}

type asset struct {
	URL             string `json:"url"`
	SHA256          string `json:"sha256"`
	InstallerURL    string `json:"installerUrl"`
	InstallerSHA256 string `json:"installerSha256"`
}

func (o Options) maxSize() int64 {
	if o.MaxSize > 0 {
		return o.MaxSize
	}
	return defaultMaxSize
}

func (o Options) stallTimeout() time.Duration {
	if o.StallTimeout > 0 {
		return o.StallTimeout
	}
	return stallTimeout
}

func (o Options) platform() string {
	if o.Platform != "" {
		return o.Platform
	}
	return runtime.GOOS + "-" + runtime.GOARCH
}

// client returns a copy of the configured client whose redirect policy enforces the cap
// and the https requirement; the caller's client is never modified.
func (o Options) client() *http.Client {
	var c http.Client
	if o.HTTPClient != nil {
		c = *o.HTTPClient
	}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return ErrRedirects
		}
		return o.checkURL(req.URL)
	}
	return &c
}

func (o Options) checkURL(u *url.URL) error {
	switch u.Scheme {
	case "https":
	case "http":
		if !o.AllowInsecure {
			return ErrInsecure
		}
	default:
		return ErrInsecure
	}
	if u.Host == "" {
		return fmt.Errorf("%w: no host", ErrBadManifest)
	}
	return nil
}

func (o Options) checkRawURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: url", ErrBadManifest)
	}
	return o.checkURL(u)
}

func validSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// Check fetches the manifest and returns the update for the platform, or nil, nil when
// current is already the same or newer. ErrNoAsset means the manifest has a newer version
// but no build for the platform.
func Check(ctx context.Context, manifestURL, current string, o Options) (*Update, error) {
	if err := o.checkRawURL(manifestURL); err != nil {
		return nil, err
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, checkTimeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: url", ErrBadManifest)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := o.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d", ErrHTTPStatus, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxManifestSize {
		return nil, fmt.Errorf("%w: too large", ErrBadManifest)
	}
	if o.PublicKey != nil {
		if err := o.verifySignature(ctx, manifestURL, body); err != nil {
			return nil, err
		}
	}
	var m manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadManifest, err)
	}
	m.Version = strings.TrimSpace(m.Version)
	if !validVersion(m.Version) {
		return nil, fmt.Errorf("%w: version", ErrBadManifest)
	}
	if CompareVersions(current, m.Version) >= 0 {
		return nil, nil
	}
	a, ok := m.Assets[o.platform()]
	if !ok {
		return nil, ErrNoAsset
	}
	if a.URL == "" && a.InstallerURL == "" {
		return nil, fmt.Errorf("%w: empty asset", ErrBadManifest)
	}
	if err := o.checkPair(a.URL, a.SHA256); err != nil {
		return nil, err
	}
	if err := o.checkPair(a.InstallerURL, a.InstallerSHA256); err != nil {
		return nil, err
	}
	return &Update{
		Version: m.Version, Notes: m.Notes,
		URL: a.URL, SHA256: strings.ToLower(a.SHA256),
		InstallerURL: a.InstallerURL, InstallerSHA256: strings.ToLower(a.InstallerSHA256),
		verified: o.PublicKey != nil,
	}, nil
}

// signatureURL is manifestURL with ".sig" appended to the path.
func signatureURL(manifestURL string) (string, error) {
	u, err := url.Parse(manifestURL)
	if err != nil {
		return "", fmt.Errorf("%w: url", ErrBadManifest)
	}
	u.Path += ".sig"
	if u.RawPath != "" {
		u.RawPath += ".sig"
	}
	return u.String(), nil
}

// verifySignature fetches <manifestURL>.sig and checks it over body with o.PublicKey.
func (o Options) verifySignature(ctx context.Context, manifestURL string, body []byte) error {
	if len(o.PublicKey) != ed25519.PublicKeySize {
		return ErrSignature
	}
	sigURL, err := signatureURL(manifestURL)
	if err != nil {
		return err
	}
	if err := o.checkRawURL(sigURL); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sigURL, nil)
	if err != nil {
		return ErrSignature
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := o.client().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return err
		}
		return fmt.Errorf("%w: %v", ErrSignature, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: HTTP %d", ErrSignature, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSignatureSize+1))
	if err != nil || len(raw) > maxSignatureSize {
		return ErrSignature
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(sig) != ed25519.SignatureSize || !ed25519.Verify(o.PublicKey, body, sig) {
		return ErrSignature
	}
	return nil
}

// VerifyFile checks that the file at path still has the SHA-256 sum (hex) it was verified
// with. Call it right before running or installing a downloaded file: the download folder
// could have been written to after Download returned.
func VerifyFile(path, sha256hex string) error {
	if !validSHA256(sha256hex) {
		return fmt.Errorf("%w: sha256", ErrBadManifest)
	}
	want, _ := hex.DecodeString(sha256hex)
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), want) != 1 {
		return ErrChecksum
	}
	return nil
}

// DownloadDir returns a private (owner-only) folder for downloaded updates: a per-user cache
// folder, never the shared temp folder where another local user could swap the file.
// Only when there is no cache folder, a new randomly named folder in the temp folder is made.
func DownloadDir() (string, error) {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		dir := filepath.Join(base, "jumpossh", "update")
		if err := os.MkdirAll(dir, 0o700); err == nil {
			_ = os.Chmod(dir, 0o700)
			return dir, nil
		}
	}
	return os.MkdirTemp("", "jumpossh-update-")
}

// checkPair validates a url/sha256 pair: both empty is fine (the asset kind is absent),
// otherwise the URL must be acceptable and the hash 64 hex characters.
func (o Options) checkPair(rawURL, sum string) error {
	if rawURL == "" && sum == "" {
		return nil
	}
	if !validSHA256(sum) {
		return fmt.Errorf("%w: sha256", ErrBadManifest)
	}
	if rawURL == "" {
		return fmt.Errorf("%w: url", ErrBadManifest)
	}
	return o.checkRawURL(rawURL)
}

// downloadName builds the local file name from the version only, never from the URL.
func downloadName(version string, installer, exe bool) string {
	name := "jumpossh-update-" + fileSafe(version)
	if installer {
		name += "-setup"
	}
	if installer || exe {
		name += ".exe"
	}
	return name
}

// Download fetches the portable build (or the installer when useInstaller) into dir and
// returns the path of the verified file. The file is written to a temporary name, hashed
// while streaming and renamed only when the SHA-256 matches; on any failure (checksum, size,
// cancellation, network) nothing is left behind. A server that goes silent is given up after
// Options.StallTimeout (ErrStalled). prog may be nil; total is -1 when unknown.
func Download(ctx context.Context, u *Update, dir string, useInstaller bool, o Options, prog func(done, total int64)) (path string, err error) {
	if u == nil || !validVersion(u.Version) {
		return "", fmt.Errorf("%w: version", ErrBadManifest)
	}
	if o.PublicKey != nil && !u.verified {
		return "", ErrSignature // an Update that did not come from a verified Check
	}
	rawURL, sum := u.URL, u.SHA256
	if useInstaller {
		rawURL, sum = u.InstallerURL, u.InstallerSHA256
	}
	if rawURL == "" {
		return "", ErrNoAsset
	}
	if !validSHA256(sum) {
		return "", fmt.Errorf("%w: sha256", ErrBadManifest)
	}
	if err := o.checkRawURL(rawURL); err != nil {
		return "", err
	}
	want, _ := hex.DecodeString(sum)
	limit := o.maxSize()

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stall := time.AfterFunc(o.stallTimeout(), func() { cancel(ErrStalled) })
	defer stall.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("%w: url", ErrBadManifest)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := o.client().Do(req)
	if err != nil {
		if context.Cause(ctx) == ErrStalled {
			return "", ErrStalled
		}
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: HTTP %d", ErrHTTPStatus, resp.StatusCode)
	}
	total := resp.ContentLength
	if total > limit {
		return "", ErrTooLarge
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".jumpossh-update-*.part")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()

	h := sha256.New()
	var done int64
	var last time.Time
	buf := make([]byte, 32<<10)
	lr := io.LimitReader(resp.Body, limit+1)
	for {
		n, rerr := lr.Read(buf)
		if n > 0 {
			stall.Reset(o.stallTimeout())
			done += int64(n)
			if done > limit {
				return "", ErrTooLarge
			}
			h.Write(buf[:n])
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				return "", werr
			}
			if prog != nil && time.Since(last) >= 100*time.Millisecond {
				last = time.Now()
				prog(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if cerr := context.Cause(ctx); cerr != nil {
				return "", cerr
			}
			return "", rerr
		}
		if cerr := context.Cause(ctx); cerr != nil {
			return "", cerr
		}
	}
	if total >= 0 && done != total {
		return "", io.ErrUnexpectedEOF
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), want) != 1 {
		return "", ErrChecksum
	}
	if err = tmp.Sync(); err != nil {
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}
	exe := strings.HasPrefix(o.platform(), "windows")
	final := filepath.Join(dir, downloadName(u.Version, useInstaller, exe))
	if err = os.Rename(tmpName, final); err != nil {
		return "", err
	}
	if prog != nil {
		prog(done, done)
	}
	return final, nil
}
