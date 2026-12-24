package sshchain

import (
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

// HopState is how far the connection of one hop has come.
type HopState string

// States of a hop. A hop that fails is not reported: Dial returns the error then.
const (
	HopConnecting HopState = "connecting"
	HopConnected  HopState = "connected"
)

// latencyTimeout limits the one round trip that is measured when a hop has just connected.
const latencyTimeout = 5 * time.Second

// Progress is told about hop number i (0 is the first jump host, the last one the target). latency is the
// time of a round trip from here to the hop and back, through the hops before it, or -1 while unknown.
// It is called from several goroutines, for one hop always in order.
type Progress func(i int, state HopState, latency time.Duration)

// progress reports a hop as connected and, as soon as it is known, with its latency. Nothing waits for that.
func (c *Conn) progress(report Progress, i int, cl *ssh.Client) {
	if report == nil {
		return
	}
	report(i, HopConnected, -1)
	go func() {
		if d := roundTrip(cl, latencyTimeout, c.done); d >= 0 {
			report(i, HopConnected, d)
		}
	}()
}

// Latency measures a round trip to every hop, over the connections that are open; -1 where no answer came
// in time. It returns early when the chain is closed.
func (c *Conn) Latency(timeout time.Duration) []time.Duration {
	out := make([]time.Duration, len(c.clients))
	var wg sync.WaitGroup
	for i, cl := range c.clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = roundTrip(cl, timeout, c.done)
		}()
	}
	wg.Wait()
	return out
}

func roundTrip(cl *ssh.Client, timeout time.Duration, stop <-chan struct{}) time.Duration {
	start := time.Now()
	if ping(cl, timeout, stop) != pingOK {
		return -1
	}
	return time.Since(start)
}
