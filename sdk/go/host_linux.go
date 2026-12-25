package datasnoop

import (
	"bytes"
	"os"
	"strconv"
	"sync"
	"syscall"
)

// hostSampler reads the resources of the whole host, not of this process.
type hostSampler struct {
	readFile func(string) ([]byte, error)
	statfs   func(string, *syscall.Statfs_t) error

	mutex       sync.Mutex
	total, idle uint64
}

func newHostSampler() *hostSampler {
	return &hostSampler{readFile: os.ReadFile, statfs: syscall.Statfs}
}

// sample omits what it cannot read. CPU needs a previous sample.
func (sampler *hostSampler) sample() []hostReading {
	sampler.mutex.Lock()
	defer sampler.mutex.Unlock()
	readings := make([]hostReading, 0, 4)
	if total, idle, ok := sampler.cpu(); ok {
		if sampler.total > 0 && total > sampler.total && idle >= sampler.idle {
			busy := 1 - float64(idle-sampler.idle)/float64(total-sampler.total)
			readings = append(readings, hostReading{"system.cpu.utilization", "1", min(max(busy, 0), 1)})
		}
		sampler.total, sampler.idle = total, idle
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
