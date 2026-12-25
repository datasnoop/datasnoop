package datasnoop

import (
	"errors"
	"syscall"
	"testing"
)

func TestHostSamplerDescribesTheWholeHost(t *testing.T) {
	stat := "cpu  100 0 0 100 0 0 0 0 0 0\ncpu0 1 1 1 1\n"
	sampler := &hostSampler{
		readFile: func(path string) ([]byte, error) {
			if path == "/proc/stat" {
				return []byte(stat), nil
			}
			return []byte("MemTotal:       1000 kB\nMemFree:          50 kB\nMemAvailable:    250 kB\n"), nil
		},
		statfs: func(_ string, info *syscall.Statfs_t) error { info.Blocks, info.Bavail = 100, 25; return nil },
	}
	want := map[string]float64{"system.memory.utilization": 0.75, "system.memory.usage": 750 * 1024, "system.filesystem.utilization": 0.75}
	requireReadings(t, sampler.sample(), want)

	// Three quarters of the ticks since the first sample were busy.
	stat = "cpu  400 0 0 150 50 0 0 0 999 0\n"
	want["system.cpu.utilization"] = 0.75
	requireReadings(t, sampler.sample(), want)
}

func TestHostSamplerOmitsWhatItCannotRead(t *testing.T) {
	sampler := &hostSampler{
		readFile: func(string) ([]byte, error) { return nil, errors.New("unsupported") },
		statfs:   func(string, *syscall.Statfs_t) error { return errors.New("unsupported") },
	}
	requireReadings(t, sampler.sample(), map[string]float64{})
}

func requireReadings(t *testing.T, readings []hostReading, want map[string]float64) {
	t.Helper()
	if len(readings) != len(want) {
		t.Fatalf("readings = %+v, want %v", readings, want)
	}
	for _, reading := range readings {
		if value, found := want[reading.name]; !found || value != reading.value {
			t.Fatalf("reading %+v, want %v", reading, want)
		}
	}
}
