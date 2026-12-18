package sshchain

import (
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

// keepAliveConfig holds the resolved keepalive settings.
type keepAliveConfig struct {
	interval  time.Duration
	timeout   time.Duration
	maxMissed int
}

// pingResult is the outcome of one keepalive ping.
type pingResult int

const (
	pingOK      pingResult = iota // any reply (even "request denied") proves the link is alive
	pingMissed                    // no reply within the timeout
	pingBroken                    // the request failed outright: the connection is gone
	pingStopped                   // the chain was closed meanwhile
)

// keepAlive pings every hop of the chain each interval and closes the chain
// when a hop is declared dead. A negative interval disables it.
func (c *Conn) keepAlive(cfg keepAliveConfig) {
	if cfg.interval <= 0 {
		return
	}
	t := time.NewTicker(cfg.interval)
	defer t.Stop()
	misses := make([]int, len(c.clients))
	for {
		select {
		case <-c.done:
			return
		case <-t.C:
			if !c.tick(cfg, misses) {
				c.Close()
				return
			}
		}
	}
}

// tick pings all clients concurrently and updates the per-client miss
// counters. It returns false when the chain must be closed.
func (c *Conn) tick(cfg keepAliveConfig, misses []int) bool {
	res := make([]pingResult, len(c.clients))
	var wg sync.WaitGroup
	for i, cl := range c.clients {
		wg.Add(1)
		go func(i int, cl *ssh.Client) {
			defer wg.Done()
			res[i] = ping(cl, cfg.timeout, c.done)
		}(i, cl)
	}
	wg.Wait()
	alive := true
	for i, r := range res {
		if !countMiss(&misses[i], r, cfg.maxMissed) {
			// A dead pooled hop must leave the pool and end all its users,
			// not only this chain.
			if h := c.hops[i]; h != nil {
				h.kill()
			}
			alive = false
		}
	}
	return alive
}

// countMiss applies one ping result to a miss counter; false means the
// client is dead.
func countMiss(misses *int, r pingResult, maxMissed int) bool {
	switch r {
	case pingOK:
		*misses = 0
	case pingMissed:
		*misses++
		return *misses < maxMissed
	case pingBroken:
		return false
	}
	return true
}

// ping sends keepalive@openssh.com and waits for a reply at most timeout.
// The request runs in its own goroutine because SendRequest can block forever
// on a half-open TCP connection; that goroutine ends when the chain closes.
func ping(cl *ssh.Client, timeout time.Duration, stop <-chan struct{}) pingResult {
	errc := make(chan error, 1)
	go func() {
		// A false reply (the server does not know the request) is not an
		// error: any answer proves the link is alive.
		_, _, err := cl.SendRequest("keepalive@openssh.com", true, nil)
		errc <- err
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-errc:
		if err != nil {
			return pingBroken
		}
		return pingOK
	case <-timer.C:
		return pingMissed
	case <-stop:
		return pingStopped
	}
}
