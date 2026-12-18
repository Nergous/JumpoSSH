// Package sftpx is a small SFTP service over an already established ssh.Client:
// directory listing, basic file operations and recursive upload/download with
// progress reporting and cancellation.
//
// Remote paths are always slash separated and handled with package "path";
// local paths use "path/filepath". A Client is safe for concurrent use.
package sftpx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// rpcParallel is how many independent small requests (stat of a link, delete of a file) one
// operation keeps in flight.
const rpcParallel = 8

// Entry describes one remote file system entry.
type Entry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`    // full remote path (slash separated)
	Size    int64  `json:"size"`    // bytes (of the target for a symlink to a file)
	Mode    string `json:"mode"`    // e.g. "drwxr-xr-x"
	IsDir   bool   `json:"isDir"`   // true also for a symlink that points to a directory
	IsLink  bool   `json:"isLink"`  // the entry itself is a symlink
	ModTime int64  `json:"modTime"` // unix milliseconds
}

// Client is an SFTP session. Close it when done; closing does not close the
// underlying ssh.Client.
type Client struct {
	sc *sftp.Client

	// noPosixRename makes replace use the portable fallback even when the server offers
	// posix-rename (tests only).
	noPosixRename bool
}

// New opens an SFTP session (the "sftp" subsystem) over c. Cancel semantics of
// the transfers are per call (context); the session itself lives until Close
// or until c is closed.
func New(c *ssh.Client) (*Client, error) {
	if c == nil {
		return nil, errors.New("sftpx: nil ssh client")
	}
	sc, err := sftp.NewClient(c,
		sftp.UseConcurrentReads(true),
		sftp.UseConcurrentWrites(true),
	)
	if err != nil {
		return nil, fmt.Errorf("sftp: %w", err)
	}
	return &Client{sc: sc}, nil
}

// Close ends the SFTP session.
func (c *Client) Close() error { return c.sc.Close() }

// Home returns the absolute remote working directory of the session
// (normally the user's home directory).
func (c *Client) Home() (string, error) {
	h, err := c.sc.RealPath(".")
	if err != nil {
		return "", fmt.Errorf("sftp realpath: %w", err)
	}
	return h, nil
}

// List returns the entries of dir: directories first, then files, each group
// sorted case-insensitively. A symlink is reported with IsLink and IsDir set
// from its target; a broken symlink is listed as a file.
func (c *Client) List(dir string) ([]Entry, error) {
	infos, err := c.sc.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("sftp list %s: %w", dir, err)
	}
	out := make([]Entry, len(infos))
	// A symlink costs one more round trip (to learn what it points at): do those side by side.
	var wg sync.WaitGroup
	sem := make(chan struct{}, rpcParallel)
	for i, fi := range infos {
		full := path.Join(dir, fi.Name())
		if fi.Mode()&fs.ModeSymlink == 0 {
			out[i] = c.entryFrom(full, fi)
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			out[i] = c.entryFrom(full, fi)
		}()
	}
	wg.Wait()
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsDir != b.IsDir {
			return a.IsDir
		}
		la, lb := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if la != lb {
			return la < lb
		}
		return a.Name < b.Name
	})
	return out, nil
}

// entryFrom converts an lstat-style FileInfo; only symlinks cost one extra Stat.
func (c *Client) entryFrom(full string, fi os.FileInfo) Entry {
	e := Entry{
		Name:    fi.Name(),
		Path:    full,
		Size:    fi.Size(),
		Mode:    modeString(fi.Mode()),
		IsDir:   fi.IsDir(),
		ModTime: fi.ModTime().UnixMilli(),
	}
	if fi.Mode()&fs.ModeSymlink != 0 {
		e.IsLink = true
		e.IsDir = false
		if t, err := c.sc.Stat(full); err == nil {
			e.IsDir = t.IsDir()
			if !t.IsDir() {
				e.Size = t.Size()
			}
		}
	}
	return e
}

// modeString renders a mode like "drwxr-xr-x" ("l" for symlinks).
func modeString(m fs.FileMode) string {
	s := m.String()
	if m&fs.ModeSymlink != 0 && strings.HasPrefix(s, "L") {
		s = "l" + s[1:]
	}
	return s
}

// Stat returns the entry at p without following a final symlink (IsLink and
// IsDir are reported as in List).
func (c *Client) Stat(p string) (Entry, error) {
	fi, err := c.sc.Lstat(p)
	if err != nil {
		return Entry{}, fmt.Errorf("sftp stat %s: %w", p, err)
	}
	full := path.Clean(p)
	e := c.entryFrom(full, fi)
	if full == "/" || fi.Name() == "" {
		e.Name = full
	} else {
		e.Name = path.Base(full)
	}
	return e, nil
}

// Exists reports whether p exists (a broken symlink exists).
func (c *Client) Exists(p string) (bool, error) {
	_, err := c.sc.Lstat(p)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("sftp stat %s: %w", p, err)
}

// Mkdir creates one directory (the parent must exist).
func (c *Client) Mkdir(p string) error {
	if err := c.sc.Mkdir(p); err != nil {
		return fmt.Errorf("sftp mkdir %s: %w", p, err)
	}
	return nil
}

// Rename moves oldPath to newPath; it fails when newPath already exists.
func (c *Client) Rename(oldPath, newPath string) error {
	if err := c.sc.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("sftp rename %s -> %s: %w", oldPath, newPath, err)
	}
	return nil
}

// Remove deletes a file or a directory with everything inside. Symlinks are
// never followed: a symlink (even to a directory) is removed itself.
func (c *Client) Remove(p string) error {
	clean := path.Clean(p)
	if p == "" || clean == "/" || clean == "." || clean == ".." || strings.HasSuffix(clean, "/..") {
		return fmt.Errorf("sftp remove: refusing to remove %q", p)
	}
	fi, err := c.sc.Lstat(clean)
	if err != nil {
		return fmt.Errorf("sftp remove %s: %w", clean, err)
	}
	if fi.IsDir() { // Lstat-based: false for a symlink to a directory
		return c.removeDir(clean)
	}
	if err := c.sc.Remove(clean); err != nil {
		return fmt.Errorf("sftp remove %s: %w", clean, err)
	}
	return nil
}

func (c *Client) removeDir(dir string) error {
	infos, err := c.sc.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("sftp remove %s: %w", dir, err)
	}
	// Check every name before anything is deleted.
	for _, fi := range infos {
		name := fi.Name()
		if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
			return fmt.Errorf("sftp remove %s: unsafe entry name %q", dir, name)
		}
	}
	// Files go side by side (one round trip each); sub-directories one after another.
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
	)
	sem := make(chan struct{}, rpcParallel)
	fail := func(err error) {
		mu.Lock()
		if first == nil {
			first = err
		}
		mu.Unlock()
	}
	for _, fi := range infos {
		child := path.Join(dir, fi.Name())
		if fi.IsDir() {
			if err := c.removeDir(child); err != nil {
				wg.Wait()
				return err
			}
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			if err := c.sc.Remove(child); err != nil {
				fail(fmt.Errorf("sftp remove %s: %w", child, err))
			}
		}()
	}
	wg.Wait()
	if first != nil {
		return first
	}
	if err := c.sc.RemoveDirectory(dir); err != nil {
		return fmt.Errorf("sftp rmdir %s: %w", dir, err)
	}
	return nil
}
