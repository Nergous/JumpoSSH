package sshchain

import (
	"sync"
	"time"
)

// watchdog is a stoppable, pausable timer guarding one SSH handshake. When it
// expires it calls onFire (which closes the transport). It is paused while
// the user answers a prompt and re-armed with the full timeout afterwards.
// A nil *watchdog is a valid disabled watchdog.
type watchdog struct {
	mu      sync.Mutex
	d       time.Duration
	onFire  func()
	timer   *time.Timer
	gen     uint64 // invalidates callbacks of timers that were replaced
	paused  int    // number of open prompts
	stopped bool
	fired   bool
}

// newWatchdog starts a watchdog; d <= 0 returns nil (disabled).
func newWatchdog(d time.Duration, onFire func()) *watchdog {
	if d <= 0 {
		return nil
	}
	w := &watchdog{d: d, onFire: onFire}
	w.mu.Lock()
	w.armLocked()
	w.mu.Unlock()
	return w
}

// armLocked (re)starts the timer for the full duration.
func (w *watchdog) armLocked() {
	if w.timer != nil {
		w.timer.Stop()
	}
	w.gen++
	gen := w.gen
	w.timer = time.AfterFunc(w.d, func() { w.fire(gen) })
}

func (w *watchdog) fire(gen uint64) {
	w.mu.Lock()
	if w.stopped || w.paused > 0 || gen != w.gen {
		w.mu.Unlock()
		return
	}
	w.fired = true
	w.mu.Unlock()
	w.onFire()
}

// pause suspends the countdown (a prompt is open). Calls nest.
func (w *watchdog) pause() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return
	}
	w.paused++
	if w.timer != nil {
		w.timer.Stop()
	}
	w.gen++
}

// resume re-arms the full timeout once the last open prompt is answered.
func (w *watchdog) resume() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped || w.paused == 0 {
		return
	}
	w.paused--
	if w.paused == 0 {
		w.armLocked()
	}
}

// stop disarms the watchdog for good (the handshake is over).
func (w *watchdog) stop() {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopped = true
	w.gen++
	if w.timer != nil {
		w.timer.Stop()
	}
}

// timedOut reports whether the watchdog expired and closed the transport.
func (w *watchdog) timedOut() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.fired
}
