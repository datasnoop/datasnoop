package datasnoop

import (
	"errors"
	"log/slog"
	"syscall"
	"testing"
	"time"
)

func TestHostSamplerDescribesTheWholeHost(t *testing.T) {
	now := time.Unix(1000, 0)
	stat := "cpu  100 0 0 100 0 0 0 0 0 0\ncpu0 1 1 1 1\n"
	sampler := &hostSampler{
		now: func() time.Time { return now },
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
	now = now.Add(minimumCPUInterval - time.Millisecond)
	requireReadings(t, sampler.sample(), want)

	// The short interval above must not replace the first reading.
	now = now.Add(time.Millisecond)
	want["system.cpu.utilization"] = 0.75
	requireReadings(t, sampler.sample(), want)
}

func TestHostSamplerOmitsWhatItCannotRead(t *testing.T) {
	sampler := &hostSampler{
		now:      time.Now,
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

func TestUnsupportedHostStillDeliversOperationsAndLogs(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, func(chosen *settings) {
		chosen.hostInterval = 10 * time.Millisecond
		chosen.sampler = &hostSampler{
			now:      time.Now,
			readFile: func(string) ([]byte, error) { return nil, errors.New("unsupported") },
			statfs:   func(string, *syscall.Statfs_t) error { return errors.New("unsupported") },
		}
	})
	operate(client, slog.New(client.LogHandler(nil)))
	time.Sleep(50 * time.Millisecond)
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 1 || received.spans != 1 || len(received.points) != 0 || client.Stats() != (Stats{}) {
		t.Fatalf("logs = %d, operations = %d, measurements = %v, stats = %+v", len(received.logs), received.spans, received.points, client.Stats())
	}
}
