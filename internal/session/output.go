package session

import (
	"encoding/base64"
	"io"
	"sync"
	"time"
)

// --- output with batching and flow control -----------------------------------------

const (
	flushDelay    = 8 * 1000 * 1000 // 8 ms
	flushSize     = 32 * 1024
	highWatermark = 512 * 1024 // unacknowledged bytes after which the SSH reader is paused
)

type outWriter struct {
	em Emitter
	id string

	emitMu sync.Mutex // keeps the order of emitted chunks

	mu      sync.Mutex
	cond    *sync.Cond
	buf     []byte
	timer   timerHandle
	unacked int
	closed  bool
	held    bool // output is kept back (Hold)
	holdEnd timerHandle
}

type timerHandle interface{ Stop() bool }

func newOutWriter(em Emitter, id string) *outWriter {
	w := &outWriter{em: em, id: id}
	w.cond = sync.NewCond(&w.mu)
	return w
}

// Write queues output; it blocks while the frontend is far behind.
func (w *outWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	for w.unacked >= highWatermark && !w.closed {
		w.cond.Wait()
	}
	if w.closed {
		w.mu.Unlock()
		return 0, io.ErrClosedPipe
	}
	w.buf = append(w.buf, p...)
	w.unacked += len(p)
	big := len(w.buf) >= flushSize
	if !big && w.timer == nil {
		w.timer = afterFunc(flushDelay, w.flush)
	}
	w.mu.Unlock()
	if big {
		w.flush()
	}
	return len(p), nil
}

// flush sends what is queued (nothing while the output is held).
func (w *outWriter) flush() {
	w.emitMu.Lock()
	defer w.emitMu.Unlock()
	w.mu.Lock()
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	if w.held {
		w.mu.Unlock()
		return
	}
	data := w.buf
	w.buf = nil
	w.mu.Unlock()
	if len(data) == 0 {
		return
	}
	w.em.Emit("term:data", map[string]any{
		"id": w.id, "data": base64.StdEncoding.EncodeToString(data), "size": len(data),
	})
}

func (w *outWriter) ack(n int) {
	if n <= 0 {
		return
	}
	w.mu.Lock()
	w.unacked -= n
	if w.unacked < 0 {
		w.unacked = 0
	}
	w.mu.Unlock()
	w.cond.Broadcast()
}

const (
	holdWait    = 3 * time.Second  // how long hold waits for the frontend to draw what it was sent
	holdMaximum = 60 * time.Second // a hold nobody releases ends after this
)

// hold keeps further output back and waits until all output already sent has been acknowledged.
func (w *outWriter) hold() {
	w.mu.Lock()
	w.held = true
	if w.holdEnd != nil {
		w.holdEnd.Stop()
	}
	w.holdEnd = afterFunc(int(holdMaximum), w.release)
	w.mu.Unlock()
	// A flush that was already running has finished once it lets go of emitMu.
	w.emitMu.Lock()
	w.emitMu.Unlock() //nolint:staticcheck // the empty section is the point: wait for a running flush
	deadline := time.Now().Add(holdWait)
	for time.Now().Before(deadline) {
		w.mu.Lock()
		settled := w.closed || w.unacked <= len(w.buf) // everything not acknowledged is still queued here
		w.mu.Unlock()
		if settled {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// release ends a hold and sends what was kept back.
func (w *outWriter) release() {
	w.mu.Lock()
	w.held = false
	if w.holdEnd != nil {
		w.holdEnd.Stop()
		w.holdEnd = nil
	}
	w.mu.Unlock()
	w.flush()
}

func (w *outWriter) close() {
	w.mu.Lock()
	w.closed = true
	if w.holdEnd != nil {
		w.holdEnd.Stop()
		w.holdEnd = nil
	}
	w.mu.Unlock()
	w.cond.Broadcast()
}
