package monitor

import (
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"jumpossh/internal/sshtest"
)

const linux = `Welcome to the server, cpu 1 2 3!
@jumpossh-monitor
93784.52 300000.10
0.52 0.61 0.70 2/345 9999
@mem
MemTotal:        8000000 kB
MemFree:          500000 kB
MemAvailable:    6000000 kB
Buffers:          100000 kB
Cached:          4000000 kB
SwapTotal:       1000000 kB
SwapFree:         750000 kB
@cpu
cpu  100 0 100 700 100 0 0 0 50 0
cpu0 50 0 50 350 50 0 0 0 25 0
cpu1 50 0 50 350 50 0 0 0 25 0
@df
Filesystem     1024-blocks     Used Available Capacity Mounted on
udev               4000000        0   4000000       0% /dev
tmpfs               800000     1000    799000       1% /run
/dev/sda1         10000000  6000000   3000000      67% /
/dev/sda1         10000000  6000000   3000000      67% /var/lib/bind
/dev/loop3           64000    64000         0     100% /snap/core/1
/dev/sdb1          2000000   500000   1500000      25% /mnt/my data
`

func TestParse(t *testing.T) {
	s, cpu, err := parse(linux)
	if err != nil {
		t.Fatal(err)
	}
	want := Sample{
		Cores: 2, Load: [3]float64{0.52, 0.61, 0.70}, Uptime: 93784,
		MemTotal: 8000000 * 1024, MemUsed: 2000000 * 1024, SwapTotal: 1000000 * 1024, SwapUsed: 250000 * 1024,
		Disks: []Disk{
			{Mount: "/", Used: 6000000 * 1024, Avail: 3000000 * 1024},
			{Mount: "/mnt/my data", Used: 500000 * 1024, Avail: 1500000 * 1024},
		},
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got %+v", s)
	}
	if cpu != (cpuTime{busy: 200, total: 1000}) {
		t.Errorf("cpu %+v", cpu)
	}

	old, _, err := parse(strings.Replace(linux, "MemAvailable", "Other", 1))
	if err != nil || old.MemUsed != (8000000-4600000)*1024 {
		t.Errorf("an old kernel: %d, %v", old.MemUsed, err)
	}
	// In a container the root is an overlay.
	c, _, err := parse(strings.Replace(linux, "/dev/sda1 ", "overlay ", 1))
	if err != nil || len(c.Disks) == 0 || c.Disks[0].Mount != "/" {
		t.Errorf("a container: %+v, %v", c.Disks, err)
	}
	for _, out := range []string{"", "This is a router.\n", marker, marker + "\n@mem\n@cpu\n@df\n", "'sh' is not recognized as an internal command"} {
		if _, _, err := parse(out); !errors.Is(err, errUnsupported) {
			t.Errorf("%q: %v", out, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(linux)
	f.Add(marker + "\nNaN\nInf 1 2\n@df\na b c d 5% \n")
	f.Fuzz(func(t *testing.T, out string) {
		s, _, _ := parse(out)
		if len(s.Disks) > maxDisks || s.MemUsed > s.MemTotal {
			t.Errorf("%+v", s)
		}
	})
}

func TestCPUBetweenTwoReadings(t *testing.T) {
	if p := (cpuTime{busy: 250, total: 1200}).since(cpuTime{busy: 200, total: 1000}); p == nil || *p != 25 {
		t.Errorf("load %v, want 25", p)
	}
	for _, now := range []cpuTime{{200, 1000}, {5, 20}} { // no time has passed; the server was restarted
		if p := now.since(cpuTime{200, 1000}); p != nil {
			t.Errorf("load %v from %v", *p, now)
		}
	}
}

type fixture struct {
	hub      *Hub
	mu       sync.Mutex
	client   *ssh.Client
	sessions map[string]string
	events   chan Event
}

func setup(t *testing.T, exec func(cmd string) string) *fixture {
	t.Helper()
	srv := sshtest.Start(t, sshtest.Options{User: "tu", Password: "tp", Exec: exec})
	c, err := ssh.Dial("tcp", srv.Addr(), &ssh.ClientConfig{
		User: "tu", Auth: []ssh.AuthMethod{ssh.Password("tp")}, HostKeyCallback: ssh.FixedHostKey(srv.HostKey()), Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	f := &fixture{client: c, sessions: map[string]string{"srv": "s1"}, events: make(chan Event, 10)}
	f.hub = &Hub{
		Sessions: func() map[string]string {
			f.mu.Lock()
			defer f.mu.Unlock()
			out := map[string]string{}
			for k, v := range f.sessions {
				out[k] = v
			}
			return out
		},
		SSH:  func(string) (*ssh.Client, error) { return c, nil },
		Emit: func(_ string, p any) { f.events <- p.(Event) },
	}
	return f
}

func (f *fixture) event(t *testing.T) Event {
	t.Helper()
	select {
	case ev := <-f.events:
		return ev
	case <-time.After(5 * time.Second):
		t.Fatal("no measurement came")
		return Event{}
	}
}

// idle waits until the measurement that runs is done with.
func (f *fixture) idle(t *testing.T) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		f.hub.mu.Lock()
		s := f.hub.servers["srv"]
		busy := s != nil && s.busy
		f.hub.mu.Unlock()
		if !busy {
			return
		}
	}
	t.Fatal("still measuring")
}

func TestPollMeasuresConnectedServers(t *testing.T) {
	var n atomic.Int32
	f := setup(t, func(cmd string) string {
		if cmd != command {
			t.Errorf("ran %q", cmd)
		}
		if n.Add(1) == 1 {
			return linux
		}
		return strings.Replace(linux, "cpu  100 0 100 700", "cpu  200 0 100 1000", 1)
	})
	if got := f.hub.Poll([]string{"other", "srv"}); !reflect.DeepEqual(got, []string{"srv"}) {
		t.Fatalf("connected %v", got)
	}
	if ev := f.event(t); ev.Server != "srv" || ev.Sample.CPU != nil || ev.Sample.Cores != 2 {
		t.Errorf("first %+v", ev)
	}
	f.hub.Poll([]string{"srv"})
	if ev := f.event(t); ev.Sample.CPU == nil || *ev.Sample.CPU != 25 {
		t.Errorf("second %+v", ev)
	}
	f.hub.Poll(nil) // switched off for the server
	f.idle(t)
	if n.Load() != 2 {
		t.Errorf("%d measurements, want 2", n.Load())
	}
}

func TestUnsupportedServerIsAskedOnce(t *testing.T) {
	var n atomic.Int32
	f := setup(t, func(string) string { n.Add(1); return "% Invalid input detected\n" })
	for range 4 {
		f.hub.Poll([]string{"srv"})
		f.idle(t)
	}
	if n.Load() != 1 {
		t.Errorf("asked %d times", n.Load())
	}
	f.mu.Lock()
	f.sessions["srv"] = "s2" // connected anew: it may be another system
	f.mu.Unlock()
	f.hub.Poll([]string{"srv"})
	f.idle(t)
	if n.Load() != 2 || len(f.events) != 0 {
		t.Errorf("asked %d times, %d events", n.Load(), len(f.events))
	}
}

func TestStuckServerGetsOneQuestionAtATime(t *testing.T) {
	defer func(d time.Duration) { timeout = d }(timeout)
	timeout = 300 * time.Millisecond
	var n atomic.Int32
	release := make(chan struct{})
	defer close(release)
	f := setup(t, func(string) string { n.Add(1); <-release; return linux })
	for range 10 {
		f.hub.Poll([]string{"srv"})
	}
	f.idle(t)
	if n.Load() != 1 {
		t.Errorf("asked %d times before an answer", n.Load())
	}
	for range 5 {
		f.hub.Poll([]string{"srv"})
		f.idle(t)
	}
	if n.Load() != maxFailures {
		t.Errorf("asked %d times, want to give up after %d", n.Load(), maxFailures)
	}
}

func TestEndedSessionIsForgotten(t *testing.T) {
	f := setup(t, func(string) string { return linux })
	f.hub.Poll([]string{"srv"})
	f.event(t)
	f.mu.Lock()
	f.sessions = nil
	f.mu.Unlock()
	if got := f.hub.Poll([]string{"srv"}); len(got) != 0 || len(f.hub.servers) != 0 {
		t.Errorf("connected %v, remembered %v", got, f.hub.servers)
	}
}
