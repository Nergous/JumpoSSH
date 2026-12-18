package sftpx

import (
	"context"
	"io"
	"sync"
	"time"
)

// Progress is the state of a running transfer.
type Progress struct {
	Name    string // file currently transferred (base name, or relative path inside a directory transfer)
	Done    int64  // bytes done of the whole operation
	Total   int64  // bytes total of the whole operation (computed up front; 0 if unknown)
	Files   int    // files finished so far
	Skipped int    // entries left out because they are not regular files (sockets, devices, symlinked directories, broken links)
}

// ProgressFunc receives progress updates: at most about ten times per second
// plus one final call after a successful transfer (with Done == Total). It runs
// on the goroutine doing the transfer and must not block for long; it may call
// the context's cancel function.
type ProgressFunc func(Progress)

const progressInterval = 100 * time.Millisecond

// tracker throttles ProgressFunc calls. It is safe for concurrent use.
type tracker struct {
	mu   sync.Mutex
	fn   ProgressFunc
	p    Progress
	last time.Time
}

func newTracker(fn ProgressFunc, total int64, skipped int) *tracker {
	return &tracker{fn: fn, p: Progress{Total: total, Skipped: skipped}}
}

func (t *tracker) start(name string) {
	t.mu.Lock()
	t.p.Name = name
	t.mu.Unlock()
}

func (t *tracker) add(n int) {
	if n <= 0 {
		return
	}
	t.mu.Lock()
	t.p.Done += int64(n)
	t.emitLocked(false)
	t.mu.Unlock()
}

func (t *tracker) fileDone() {
	t.mu.Lock()
	t.p.Files++
	t.mu.Unlock()
}

// finish reports the end of a successful transfer; when files changed size
// during the transfer Total is corrected so that Done == Total.
func (t *tracker) finish() {
	t.mu.Lock()
	t.p.Total = t.p.Done
	t.emitLocked(true)
	t.mu.Unlock()
}

func (t *tracker) emitLocked(force bool) {
	if t.fn == nil {
		return
	}
	now := time.Now()
	if !force && !t.last.IsZero() && now.Sub(t.last) < progressInterval {
		return
	}
	t.last = now
	t.fn(t.p)
}

// ctxWriter stops a copy as soon as the context is done and counts bytes.
type ctxWriter struct {
	ctx context.Context
	w   io.Writer
	t   *tracker
}

func (w *ctxWriter) Write(b []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := w.w.Write(b)
	w.t.add(n)
	return n, err
}

// ctxReader stops a copy as soon as the context is done and counts bytes.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
	t   *tracker
}

func (r *ctxReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.r.Read(b)
	r.t.add(n)
	return n, err
}
