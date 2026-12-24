package sftpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"runtime"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	partSuffix = ".part"
	posixRen   = "posix-rename@openssh.com"
)

var isWindows = runtime.GOOS == "windows"

// cancelGrace is how long a cancelled transfer waits for its blocked copy to notice
// before it gives up on it (the copy is then finished and cleaned up in the background).
var cancelGrace = time.Second

// item is one planned file or directory of a recursive transfer.
type item struct {
	rel  string // slash separated, relative to the transfer root ("" = the root itself)
	src  string // source path (remote for downloads, local for uploads)
	dir  bool
	size int64
	mode fs.FileMode // permission bits of the source: local (uploads) or remote (downloads)
}

type plan struct {
	items   []item
	total   int64
	skipped int
}

// ---------------------------------------------------------------- helpers

// onceCloser makes Close idempotent and safe to call from several goroutines (a cancelled
// transfer closes its handle from context.AfterFunc while the normal path may close it too).
type onceCloser struct {
	once sync.Once
	c    io.Closer
	err  error
}

func (o *onceCloser) Close() error {
	o.once.Do(func() { o.err = o.c.Close() })
	return o.err
}

// runInterruptible runs a blocking copy in its own goroutine. When ctx ends first it calls
// interrupt (which should close the local handle so a blocked local read or write fails),
// waits up to cancelGrace for the copy to return and then reports ctx.Err() either way.
// The returned channel is closed when the copy has really returned; a caller that finds
// it still open must not touch the handles the copy uses until it is.
func runInterruptible(ctx context.Context, fn func() error, interrupt func()) (<-chan struct{}, error) {
	res := make(chan error, 1)
	fin := make(chan struct{})
	go func() {
		err := fn()
		close(fin) // before the result: who has the result may rely on fin
		res <- err
	}()
	select {
	case err := <-res:
		return fin, err
	case <-ctx.Done():
	}
	interrupt()
	t := time.NewTimer(cancelGrace)
	defer t.Stop()
	select {
	case <-fin:
	case <-t.C:
	}
	return fin, ctx.Err()
}

func isClosed(ch <-chan struct{}) bool {
	if ch == nil {
		return true
	}
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// afterFinished runs f now when the copy behind fin is over, otherwise as soon as it is.
func afterFinished(fin <-chan struct{}, f func()) {
	if isClosed(fin) {
		f()
		return
	}
	go func() {
		<-fin
		f()
	}()
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// truncRunes shortens s to at most n runes.
func truncRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

// within reports whether target is root or lies below it.
func within(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || filepath.IsLocal(rel)
}
