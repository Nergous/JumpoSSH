package monitor

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// marker precedes the output of the command: a login script may print text of its own before it.
const marker = "@jumpossh-monitor"

// command is run by whatever login shell the user has, so everything is inside sh -c with single quotes,
// which bash, zsh, fish and csh all read the same way. df -l leaves network file systems alone: asking a
// dead one would hang. BusyBox has no -l; it is asked for the root only.
const command = `sh -c 'echo ` + marker + `; cat /proc/uptime /proc/loadavg; echo @mem; cat /proc/meminfo; ` +
	`echo @cpu; grep ^cpu /proc/stat; echo @df; LC_ALL=C df -kPl 2>/dev/null || df -kP /' 2>/dev/null`

const maxDisks = 12

// Disk is a mounted file system; sizes are in bytes.
type Disk struct {
	Mount string `json:"mount"`
	Used  uint64 `json:"used"`
	// Avail is what is left for ordinary users: Used + Avail is less than the size of the disk.
	Avail uint64 `json:"avail"`
}

// Sample is one measurement. Sizes are in bytes.
type Sample struct {
	// CPU is the load in percent since the previous measurement; nil for the first one.
	CPU   *float64   `json:"cpu"`
	Cores int        `json:"cores"`
	Load  [3]float64 `json:"load"`
	// MemUsed is what programs use; the file cache does not count.
	MemUsed   uint64 `json:"memUsed"`
	MemTotal  uint64 `json:"memTotal"`
	SwapUsed  uint64 `json:"swapUsed"`
	SwapTotal uint64 `json:"swapTotal"`
	Uptime    int64  `json:"uptime"` // seconds
	Disks     []Disk `json:"disks"`
}

// cpuTime are the counters of the kernel since the start of the system.
type cpuTime struct{ busy, total uint64 }

// since returns the load in percent between two readings, nil when it cannot be told (the counters
// were reset by a restart, or no time has passed).
func (c cpuTime) since(prev cpuTime) *float64 {
	if c.total <= prev.total || c.busy < prev.busy {
		return nil
	}
	p := math.Min(100, 100*float64(c.busy-prev.busy)/float64(c.total-prev.total))
	return &p
}

var errUnsupported = errors.New("not a system that can be measured")

// parse reads the output of command. Without the figures of /proc it is errUnsupported.
func parse(out string) (Sample, cpuTime, error) {
	s := Sample{Disks: []Disk{}}
	var cpu cpuTime
	_, out, ok := strings.Cut(out, marker)
	if !ok {
		return s, cpu, errUnsupported
	}
	mem := map[string]uint64{}
	section, line := "", 0
	seen := map[string]bool{}
	for _, l := range strings.Split(out, "\n")[1:] {
		l = strings.TrimRight(l, "\r")
		if l == "@mem" || l == "@cpu" || l == "@df" {
			section = l
			continue
		}
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		switch section {
		case "": // uptime, then loadavg
			if line == 0 {
				s.Uptime = int64(number(f[0]))
			} else if line == 1 && len(f) >= 3 {
				s.Load = [3]float64{number(f[0]), number(f[1]), number(f[2])}
			}
			line++
		case "@mem":
			if len(f) >= 2 {
				mem[strings.TrimSuffix(f[0], ":")] = kib(f[1])
			}
		case "@cpu":
			if f[0] == "cpu" {
				cpu = cpuTimes(f[1:])
			} else {
				s.Cores++
			}
		case "@df":
			if d, ok := disk(l, f); ok && !seen[f[0]] && len(s.Disks) < maxDisks {
				seen[f[0]] = true // a bind mount shows the same device again
				s.Disks = append(s.Disks, d)
			}
		}
	}
	if mem["MemTotal"] == 0 || cpu.total == 0 {
		return s, cpu, errUnsupported
	}
	free, known := mem["MemAvailable"]
	if !known { // kernels before 3.14
		free = mem["MemFree"] + mem["Buffers"] + mem["Cached"]
	}
	s.MemTotal, s.MemUsed = mem["MemTotal"], less(mem["MemTotal"], free)
	s.SwapTotal, s.SwapUsed = mem["SwapTotal"], less(mem["SwapTotal"], mem["SwapFree"])
	return s, cpu, nil
}

// cpuTimes adds up: user nice system idle iowait irq softirq steal. What follows (guest) is part of user.
func cpuTimes(f []string) cpuTime {
	var c cpuTime
	for i, x := range f {
		if i > 7 {
			break
		}
		n, err := strconv.ParseUint(x, 10, 64)
		if err != nil {
			return cpuTime{}
		}
		c.total += n
		if i != 3 && i != 4 {
			c.busy += n
		}
	}
	return c
}

// notDisks are file systems in memory or images: full or empty, they tell nothing.
var notDisks = map[string]bool{"tmpfs": true, "devtmpfs": true, "udev": true, "dev": true, "run": true, "none": true, "shm": true, "efivarfs": true, "overlay": true}

// disk reads "device blocks used available capacity mount"; the mount point may contain spaces.
func disk(line string, f []string) (Disk, bool) {
	if len(f) < 6 || !strings.HasSuffix(f[4], "%") {
		return Disk{}, false // the header among others
	}
	mount := strings.TrimSpace(line[strings.Index(line, f[4])+len(f[4]):])
	d := Disk{Mount: mount, Used: kib(f[2]), Avail: kib(f[3])}
	if mount != "/" && (notDisks[f[0]] || strings.HasPrefix(f[0], "/dev/loop")) {
		return Disk{}, false
	}
	return d, d.Used+d.Avail > 0
}

func number(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) { // neither can be sent as JSON
		return 0
	}
	return n
}

func kib(s string) uint64 {
	n, err := strconv.ParseUint(s, 10, 53) // more would lose digits in the page, and overflow here
	if err != nil {
		return 0
	}
	return n * 1024
}

func less(a, b uint64) uint64 {
	if b > a {
		return 0
	}
	return a - b
}
