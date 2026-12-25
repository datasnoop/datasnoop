package datasnoop

import (
	"bytes"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// minimumCPUInterval is the shortest interval that gives a meaningful CPU value,
// because the kernel counts time in steps of about 10 ms.
const minimumCPUInterval = time.Second

// hostSampler reads the resources of the whole host, not of this process.
type hostSampler struct {
	now      func() time.Time
	readFile func(string) ([]byte, error)
	statfs   func(string, *syscall.Statfs_t) error

	mutex       sync.Mutex
	total, idle uint64
	cpuReadAt   time.Time
}

func newHostSampler() *hostSampler {
	return &hostSampler{now: time.Now, readFile: os.ReadFile, statfs: syscall.Statfs}
}

// sample omits what it cannot read. CPU needs an earlier reading.
func (sampler *hostSampler) sample() []hostReading {
	sampler.mutex.Lock()
	defer sampler.mutex.Unlock()
	readings := make([]hostReading, 0, 4)
	now := sampler.now()
	if total, idle, ok := sampler.cpu(); ok && (sampler.cpuReadAt.IsZero() || now.Sub(sampler.cpuReadAt) >= minimumCPUInterval) {
		if sampler.total > 0 && total > sampler.total && idle >= sampler.idle {
			busy := 1 - float64(idle-sampler.idle)/float64(total-sampler.total)
			readings = append(readings, hostReading{"system.cpu.utilization", "1", min(max(busy, 0), 1)})
		}
		sampler.total, sampler.idle, sampler.cpuReadAt = total, idle, now
	}
	if total, available, ok := sampler.memory(); ok {
		used := total - available
		readings = append(readings,
			hostReading{"system.memory.utilization", "1", float64(used) / float64(total)},
			hostReading{"system.memory.usage", "By", float64(used)})
	}
	var filesystem syscall.Statfs_t
	if sampler.statfs("/", &filesystem) == nil && filesystem.Blocks > 0 && filesystem.Bavail <= filesystem.Blocks {
		readings = append(readings, hostReading{"system.filesystem.utilization", "1", float64(filesystem.Blocks-filesystem.Bavail) / float64(filesystem.Blocks)})
	}
	return readings
}

// cpu returns the total and idle ticks of every processor since boot.
func (sampler *hostSampler) cpu() (total, idle uint64, ok bool) {
	contents, err := sampler.readFile("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	line, _, _ := bytes.Cut(contents, []byte("\n"))
	fields := bytes.Fields(line)
	if len(fields) < 5 || string(fields[0]) != "cpu" {
		return 0, 0, false
	}
	// Guest time, after the eighth value, is already part of user time.
	for index, field := range fields[1:min(len(fields), 9)] {
		value, err := strconv.ParseUint(string(field), 10, 64)
		if err != nil {
			return 0, 0, false
		}
		total += value
		// The fourth and fifth values are idle and waiting for input or output.
		if index == 3 || index == 4 {
			idle += value
		}
	}
	return total, idle, true
}

// memory returns the total and available bytes of the host.
func (sampler *hostSampler) memory() (total, available uint64, ok bool) {
	contents, err := sampler.readFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	var hasAvailable bool
	for line := range bytes.Lines(contents) {
		fields := bytes.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseUint(string(fields[1]), 10, 64)
		if err != nil {
			continue
		}
		switch string(fields[0]) {
		case "MemTotal:":
			total = value * 1024
		case "MemAvailable:":
			available, hasAvailable = value*1024, true
		}
	}
	return total, available, hasAvailable && total > 0 && available <= total
}
