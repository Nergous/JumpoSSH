package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testPlatform = "linux-amd64"

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func testOpts() Options {
	return Options{AllowInsecure: true, Platform: testPlatform}
}

// manifestServer serves body as the manifest and returns its URL.
func manifestServer(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func goodManifest(version, url, sha string) string {
	return fmt.Sprintf(`{"version":%q,"notes":"n","assets":{%q:{"url":%q,"sha256":%q}}}`, version, testPlatform, url, sha)
}

func TestCheckNewer(t *testing.T) {
	sha := sum([]byte("x"))
	body := fmt.Sprintf(`{"version":"1.2.0","notes":"hello","assets":{%q:{"url":"http://h/a","sha256":%q,"installerUrl":"http://h/s.exe","installerSha256":%q}}}`,
		testPlatform, strings.ToUpper(sha), sha)
	u, err := Check(context.Background(), manifestServer(t, body), "1.1.0", testOpts())
	if err != nil {
		t.Fatal(err)
	}
	if u == nil || u.Version != "1.2.0" || u.Notes != "hello" || u.URL != "http://h/a" || u.SHA256 != sha ||
		u.InstallerURL != "http://h/s.exe" || u.InstallerSHA256 != sha {
		t.Fatalf("unexpected update: %+v", u)
	}
}

func TestCheckSameAndOlder(t *testing.T) {
	// No asset for the platform: irrelevant when there is nothing newer.
	url := manifestServer(t, `{"version":"1.2.0","assets":{}}`)
	for _, cur := range []string{"1.2.0", "v1.2.0", "1.3.0", "1.2.0+x"} {
		u, err := Check(context.Background(), url, cur, testOpts())
		if u != nil || err != nil {
			t.Errorf("current %s: got %+v, %v", cur, u, err)
		}
	}
}

func TestCheckMissingAsset(t *testing.T) {
	url := manifestServer(t, `{"version":"1.2.0","assets":{"windows-amd64":{"url":"http://h/a","sha256":"`+sum(nil)+`"}}}`)
	_, err := Check(context.Background(), url, "1.0.0", testOpts())
	if !errors.Is(err, ErrNoAsset) {
		t.Fatalf("got %v, want ErrNoAsset", err)
	}
}

func TestCheckBadManifest(t *testing.T) {
	okSha := sum([]byte("x"))
	cases := map[string]string{
		"not json":      `<html>`,
		"empty":         ``,
		"no version":    `{"assets":{}}`,
		"path version":  goodManifest("../../evil", "http://h/a", okSha),
		"slash version": goodManifest("1.0/2", "http://h/a", okSha),
		"short sha":     goodManifest("1.2.0", "http://h/a", "abcd"),
		"non-hex sha":   goodManifest("1.2.0", "http://h/a", strings.Repeat("z", 64)),
		"no sha":        goodManifest("1.2.0", "http://h/a", ""),
		"empty asset":   `{"version":"1.2.0","assets":{"` + testPlatform + `":{}}}`,
		"url no host":   goodManifest("1.2.0", "https:///just/a/path", okSha),
		"ftp url":       goodManifest("1.2.0", "ftp://h/a", okSha),
		"installer sha": `{"version":"1.2.0","assets":{"` + testPlatform + `":{"url":"http://h/a","sha256":"` + okSha + `","installerUrl":"http://h/s","installerSha256":"12"}}}`,
	}
	for name, body := range cases {
		_, err := Check(context.Background(), manifestServer(t, body), "1.0.0", testOpts())
		if name == "ftp url" {
			if !errors.Is(err, ErrInsecure) {
				t.Errorf("%s: got %v, want ErrInsecure", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrBadManifest) {
			t.Errorf("%s: got %v, want ErrBadManifest", name, err)
		}
	}
}

func TestCheckOversizedManifest(t *testing.T) {
	pad := strings.Repeat("a", 2<<20)
	body := `{"version":"1.2.0","notes":"` + pad + `","assets":{}}`
	_, err := Check(context.Background(), manifestServer(t, body), "1.0.0", testOpts())
	if !errors.Is(err, ErrBadManifest) {
		t.Fatalf("got %v, want ErrBadManifest", err)
	}
}

func TestCheckHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, err := Check(context.Background(), srv.URL, "1.0.0", testOpts())
	if !errors.Is(err, ErrHTTPStatus) {
		t.Fatalf("got %v, want ErrHTTPStatus", err)
	}
}

func TestCheckRejectsHTTP(t *testing.T) {
	url := manifestServer(t, goodManifest("1.2.0", "https://h/a", sum([]byte("x"))))
	_, err := Check(context.Background(), url, "1.0.0", Options{Platform: testPlatform})
	if !errors.Is(err, ErrInsecure) {
		t.Fatalf("got %v, want ErrInsecure", err)
	}
}

func TestCheckRejectsHTTPAsset(t *testing.T) {
	// https manifest that points at an http download is rejected without AllowInsecure.
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, goodManifest("1.2.0", "http://h/a", sum([]byte("x"))))
	}))
	defer srv.Close()
	_, err := Check(context.Background(), srv.URL, "1.0.0", Options{HTTPClient: srv.Client(), Platform: testPlatform})
	if !errors.Is(err, ErrInsecure) {
		t.Fatalf("got %v, want ErrInsecure", err)
	}
}

func TestCheckHTTPSWorks(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, goodManifest("1.2.0", "https://h/a", sum([]byte("x"))))
	}))
	defer srv.Close()
	u, err := Check(context.Background(), srv.URL, "1.0.0", Options{HTTPClient: srv.Client(), Platform: testPlatform})
	if err != nil || u == nil {
		t.Fatalf("got %+v, %v", u, err)
	}
}

func TestRedirectToHTTPRejected(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, goodManifest("1.2.0", "https://h/a", sum([]byte("x"))))
	}))
	defer plain.Close()
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	defer tlsSrv.Close()
	_, err := Check(context.Background(), tlsSrv.URL, "1.0.0", Options{HTTPClient: tlsSrv.Client(), Platform: testPlatform})
	if !errors.Is(err, ErrInsecure) {
		t.Fatalf("got %v, want ErrInsecure", err)
	}
}

func TestRedirectLoopCapped(t *testing.T) {
	var hits int
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Redirect(w, r, srv.URL+"/again", http.StatusFound)
	}))
	defer srv.Close()
	_, err := Check(context.Background(), srv.URL, "1.0.0", testOpts())
	if !errors.Is(err, ErrRedirects) {
		t.Fatalf("got %v, want ErrRedirects", err)
	}
	if hits > maxRedirects+1 {
		t.Fatalf("followed %d requests", hits)
	}
}

func TestRedirectFollowedWithinCap(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, srv.URL+"/m", http.StatusFound)
			return
		}
		fmt.Fprint(w, goodManifest("1.2.0", "http://h/a", sum([]byte("x"))))
	}))
	defer srv.Close()
	u, err := Check(context.Background(), srv.URL, "1.0.0", testOpts())
	if err != nil || u == nil {
		t.Fatalf("got %+v, %v", u, err)
	}
}

func TestCheckDoesNotMutateClient(t *testing.T) {
	c := &http.Client{}
	_, _ = Check(context.Background(), manifestServer(t, `{"version":"1.0.0"}`), "1.0.0", Options{HTTPClient: c, AllowInsecure: true})
	if c.CheckRedirect != nil {
		t.Fatal("caller's client was modified")
	}
}

func TestCheckCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := Check(ctx, srv.URL, "1.0.0", testOpts())
	if err == nil {
		t.Fatal("expected error")
	}
}

// ---- Download ----

func updateFor(t *testing.T, url string, data []byte) *Update {
	t.Helper()
	return &Update{Version: "1.2.0", URL: url, SHA256: sum(data)}
}

func dataServer(t *testing.T, data []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func dirEmpty(t *testing.T, dir string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 0 {
		names := []string{}
		for _, e := range ents {
			names = append(names, e.Name())
		}
		t.Fatalf("download dir not empty: %v", names)
	}
}

func TestDownloadOK(t *testing.T) {
	data := []byte(strings.Repeat("binary-data", 10000))
	srv := dataServer(t, data)
	dir := filepath.Join(t.TempDir(), "sub")
	var lastDone, lastTotal int64
	path, err := Download(context.Background(), updateFor(t, srv.URL+"/evil/../name.exe?x=1", data), dir, false, testOpts(),
		func(d, tot int64) { lastDone, lastTotal = d, tot })
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "jumpossh-update-1.2.0"); path != want {
		t.Fatalf("path %q, want %q", path, want)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(data) {
		t.Fatalf("content mismatch: %v", err)
	}
	if lastDone != int64(len(data)) || lastTotal != int64(len(data)) {
		t.Fatalf("progress %d/%d", lastDone, lastTotal)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Fatalf("expected a single file, got %d", len(ents))
	}
}

func TestDownloadWindowsAndInstallerNames(t *testing.T) {
	data := []byte("exe-bytes")
	srv := dataServer(t, data)
	u := &Update{Version: "1.2.0+b", URL: srv.URL, SHA256: sum(data), InstallerURL: srv.URL, InstallerSHA256: sum(data)}
	o := Options{AllowInsecure: true, Platform: "windows-amd64"}
	dir := t.TempDir()
	p, err := Download(context.Background(), u, dir, false, o, nil)
	if err != nil || filepath.Base(p) != "jumpossh-update-1.2.0_b.exe" {
		t.Fatalf("got %q, %v", p, err)
	}
	p, err = Download(context.Background(), u, dir, true, o, nil)
	if err != nil || filepath.Base(p) != "jumpossh-update-1.2.0_b-setup.exe" {
		t.Fatalf("got %q, %v", p, err)
	}
}

func TestDownloadChecksumMismatch(t *testing.T) {
	data := []byte("payload")
	srv := dataServer(t, data)
	dir := t.TempDir()
	u := &Update{Version: "1.2.0", URL: srv.URL, SHA256: sum([]byte("other"))}
	path, err := Download(context.Background(), u, dir, false, testOpts(), nil)
	if !errors.Is(err, ErrChecksum) {
		t.Fatalf("got %v, want ErrChecksum", err)
	}
	if path != "" {
		t.Fatalf("path returned on failure: %q", path)
	}
	dirEmpty(t, dir)
}

func TestDownloadInstallerChecksumUsed(t *testing.T) {
	data := []byte("setup")
	srv := dataServer(t, data)
	dir := t.TempDir()
	// Portable hash is right, installer hash is wrong: installer download must fail.
	u := &Update{Version: "1.2.0", URL: srv.URL, SHA256: sum(data), InstallerURL: srv.URL, InstallerSHA256: sum([]byte("x"))}
	if _, err := Download(context.Background(), u, dir, true, testOpts(), nil); !errors.Is(err, ErrChecksum) {
		t.Fatalf("got %v, want ErrChecksum", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadBadInput(t *testing.T) {
	data := []byte("x")
	srv := dataServer(t, data)
	dir := t.TempDir()
	cases := map[string]struct {
		u    *Update
		inst bool
		want error
	}{
		"nil":            {nil, false, ErrBadManifest},
		"bad version":    {&Update{Version: "../x", URL: srv.URL, SHA256: sum(data)}, false, ErrBadManifest},
		"bad sha":        {&Update{Version: "1.0", URL: srv.URL, SHA256: "abc"}, false, ErrBadManifest},
		"no url":         {&Update{Version: "1.0", SHA256: sum(data)}, false, ErrNoAsset},
		"no installer":   {&Update{Version: "1.0", URL: srv.URL, SHA256: sum(data)}, true, ErrNoAsset},
		"http not ok":    {&Update{Version: "1.0", URL: srv.URL, SHA256: sum(data)}, false, ErrInsecure},
		"file:// scheme": {&Update{Version: "1.0", URL: "file:///etc/passwd", SHA256: sum(data)}, false, ErrInsecure},
	}
	for name, c := range cases {
		o := testOpts()
		if name == "http not ok" {
			o.AllowInsecure = false
		}
		if _, err := Download(context.Background(), c.u, dir, c.inst, o, nil); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
	dirEmpty(t, dir)
}

func TestDownloadHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	dir := t.TempDir()
	_, err := Download(context.Background(), updateFor(t, srv.URL, []byte("x")), dir, false, testOpts(), nil)
	if !errors.Is(err, ErrHTTPStatus) {
		t.Fatalf("got %v", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadCancel(t *testing.T) {
	chunk := make([]byte, 64<<10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(8<<20))
		w.Write(chunk)
		w.(http.Flusher).Flush()
		<-r.Context().Done() // stall until the client gives up
	}))
	defer srv.Close()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u := &Update{Version: "1.2.0", URL: srv.URL, SHA256: sum([]byte("whatever"))}
	_, err := Download(ctx, u, dir, false, testOpts(), func(done, total int64) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadStalled(t *testing.T) {
	silent := func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	handlers := map[string]http.HandlerFunc{
		"no answer": silent,
		"no more data": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000")
			w.Write([]byte("start"))
			w.(http.Flusher).Flush()
			silent(w, r)
		},
	}
	for name, h := range handlers {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(h)
			defer srv.Close()
			dir := t.TempDir()
			o := testOpts()
			o.StallTimeout = 100 * time.Millisecond
			if _, err := Download(context.Background(), updateFor(t, srv.URL, []byte("x")), dir, false, o, nil); !errors.Is(err, ErrStalled) {
				t.Fatalf("got %v, want ErrStalled", err)
			}
			dirEmpty(t, dir)
		})
	}
}

// Slow is not stalled: the time counts from the last data, not from the start.
func TestDownloadSlowIsNotStalled(t *testing.T) {
	data := []byte("slowly")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, b := range data {
			w.Write([]byte{b})
			w.(http.Flusher).Flush()
			time.Sleep(150 * time.Millisecond)
		}
	}))
	defer srv.Close()
	o := testOpts()
	o.StallTimeout = 600 * time.Millisecond
	if _, err := Download(context.Background(), updateFor(t, srv.URL, data), t.TempDir(), false, o, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadPreCancelled(t *testing.T) {
	srv := dataServer(t, []byte("x"))
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Download(ctx, updateFor(t, srv.URL, []byte("x")), dir, false, testOpts(), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadOversizeContentLength(t *testing.T) {
	data := make([]byte, 4096)
	srv := dataServer(t, data)
	dir := t.TempDir()
	o := testOpts()
	o.MaxSize = 1024
	_, err := Download(context.Background(), updateFor(t, srv.URL, data), dir, false, o, nil)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadOversizeWithoutContentLength(t *testing.T) {
	// A server that lies by omission: chunked response far bigger than the cap.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 1024)
		for i := 0; i < 64; i++ {
			if _, err := w.Write(buf); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	o := testOpts()
	o.MaxSize = 4096
	u := &Update{Version: "1.2.0", URL: srv.URL, SHA256: sum([]byte("x"))}
	_, err := Download(context.Background(), u, dir, false, o, nil)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
	dirEmpty(t, dir)
}

func TestDownloadTruncatedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte("short"))
	}))
	defer srv.Close()
	dir := t.TempDir()
	u := &Update{Version: "1.2.0", URL: srv.URL, SHA256: sum([]byte("short"))}
	if _, err := Download(context.Background(), u, dir, false, testOpts(), nil); err == nil {
		t.Fatal("expected error for truncated body")
	}
	dirEmpty(t, dir)
}
