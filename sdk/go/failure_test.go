package datasnoop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	collectorlogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	"google.golang.org/grpc"
)

func closedAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func heapBytes() uint64 {
	runtime.GC()
	runtime.GC()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.HeapAlloc
}

// Queued telemetry must stay small however large the original content was.
func TestDeliveryBoundsQueuedMemory(t *testing.T) {
	const allowed = 64 << 20
	wide := []any{}
	for index := range 60 {
		wide = append(wide, "key"+strings.Repeat("x", index), strings.Repeat("v", maxValueBytes))
	}
	for name, test := range map[string]struct {
		send  func(*slog.Logger, *Client)
		drops bool
	}{
		"large value": {send: func(logger *slog.Logger, _ *Client) {
			logger.Info("large", "body", strings.Repeat("b", 1<<18))
		}},
		"large message": {send: func(logger *slog.Logger, _ *Client) {
			logger.Info(strings.Repeat("m", 1<<18))
		}},
		"part of a large text": {send: func(logger *slog.Logger, _ *Client) {
			logger.Info("small", "prefix", strings.Repeat("p", 1<<18)[:10])
		}},
		"many large values": {send: func(logger *slog.Logger, _ *Client) {
			values := append([]any{}, wide...)
			for index := 1; index < len(values); index += 2 {
				values[index] = strings.Clone(values[index].(string))
			}
			logger.Info("wide", values...)
		}, drops: true},
		"large path": {send: func(*slog.Logger, *Client) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.URL.Path = "/" + strings.Repeat("p", 1<<18)
			HTTP(http.NotFoundHandler(), nil).ServeHTTP(httptest.NewRecorder(), request)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			client := testClient(t, closedAddress(t), nil)
			defer shutdown(client, time.Millisecond)
			logger := slog.New(client.LogHandler(nil))
			before := heapBytes()
			for range 1000 {
				test.send(logger, client)
			}
			if after := heapBytes(); after > before+allowed {
				t.Fatalf("queue retains %d MiB", (after-before)>>20)
			}
			if stats := client.Stats(); stats.DroppedOperations != 0 || (stats.DroppedLogs != 0) != test.drops {
				t.Fatalf("stats = %+v, want drops = %t", stats, test.drops)
			}
		})
	}
}

type textSecret string

func (textSecret) MarshalText() ([]byte, error) { return []byte("REDACTED"), nil }

type jsonSecret struct{ Password string }

func (jsonSecret) MarshalJSON() ([]byte, error) { return []byte(`"REDACTED"`), nil }

type printedSecret struct{ Password string }

func (printedSecret) String() string { return "REDACTED" }

type valueSecret string

func (valueSecret) LogValue() slog.Value { return slog.StringValue("REDACTED") }

type account struct {
	Name     string     `json:"name"`
	Password string     `json:"-"`
	Token    textSecret `json:"token"`
}

type unsupportedAccount struct {
	Password string `json:"-"`
	Updates  chan int
}

type failingSecret string

func (failingSecret) MarshalText() ([]byte, error) { return nil, errors.New("refused") }

type panickingSecret string

func (panickingSecret) MarshalText() ([]byte, error) { panic("broken") }

type status string

type pointerText struct{ name string }

func (value *pointerText) MarshalText() ([]byte, error) { return []byte(value.name), nil }

func TestLogHandlerKeepsRedaction(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	slog.New(client.LogHandler(nil)).Info("sign in",
		"text", textSecret("hunter2"),
		"json", jsonSecret{"hunter2"},
		"printed", printedSecret{"hunter2"},
		"value", valueSecret("hunter2"),
		"account", account{Name: "ann", Password: "hunter2", Token: "hunter2"},
		"accounts", []*account{{Name: "bob", Password: "hunter2"}},
		"unsupported", unsupportedAccount{Password: "hunter2"},
		"failing", failingSecret("hunter2"),
		"panicking", panickingSecret("hunter2"),
		"nil", (*pointerText)(nil),
		"status", status("active"),
		"numbers", []int{1, 2},
		"markup", struct{ Link string }{"<a>"},
		"error", errors.New("declined"),
		"bytes", []byte("raw"),
	)
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 1 {
		t.Fatalf("logs = %d", len(received.logs))
	}
	if strings.Contains(received.logs[0].String(), "hunter2") {
		t.Fatalf("a redacted value was exported: %v", received.logs[0])
	}
	found := attributesOf(received.logs[0].GetAttributes())
	for key, want := range map[string]string{
		"text": "REDACTED", "json": `"REDACTED"`, "printed": "REDACTED", "value": "REDACTED",
		"account": `{"name":"ann","token":"REDACTED"}`, "accounts": `[{"name":"bob","token":"REDACTED"}]`,
		"failing": "!ERROR:refused", "panicking": "!PANIC: broken", "nil": "<nil>",
		"status": "active", "numbers": "[1,2]", "markup": `{"Link":"<a>"}`, "error": "declined", "bytes": "raw",
	} {
		if found[key] != want {
			t.Errorf("%s = %q, want %q", key, found[key], want)
		}
	}
	if !strings.HasPrefix(found["unsupported"], "!ERROR:") {
		t.Errorf("unsupported = %q", found["unsupported"])
	}
}

// The local JSON output and the export must agree on structured values.
func TestLogHandlerFormatsStructuresLikeTheLocalJSON(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	var local bytes.Buffer
	slog.New(client.LogHandler(slog.NewJSONHandler(&local, nil))).Info("sign in", "account", account{Name: "ann", Password: "hunter2"})
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	var line struct{ Account json.RawMessage }
	if err := json.Unmarshal(local.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	received.mutex.Lock()
	defer received.mutex.Unlock()
	if exported := attributesOf(received.logs[0].GetAttributes())["account"]; exported != string(line.Account) {
		t.Fatalf("exported %s, local %s", exported, line.Account)
	}
}

func TestShutdownWaitsForMeasurementsInFlight(t *testing.T) {
	if newHostSampler().sample() == nil {
		t.Skip("this host reports no measurements")
	}
	received := startBackend(t, func(configured *backend) {
		configured.metricDelay, configured.metricArrived = 300*time.Millisecond, make(chan struct{})
	})
	client := testClient(t, received.address, func(chosen *settings) { chosen.hostInterval = 20 * time.Millisecond })
	<-received.metricArrived
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if stats := client.Stats(); stats != (Stats{}) {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestDeliveryCountsTelemetryAfterShutdown(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	operate(client, slog.New(client.LogHandler(nil)))
	if stats := client.Stats(); stats != (Stats{DroppedOperations: 1, DroppedLogs: 1}) {
		t.Fatalf("stats = %+v", stats)
	}
}

// Every record is either delivered or counted, also while shutdown runs.
func TestDeliveryAccountsForTelemetryDuringShutdown(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	const requests = 1500
	done := make(chan struct{})
	started := make(chan struct{})
	go func() {
		defer close(done)
		for index := range requests {
			if index == 100 {
				close(started)
			}
			operate(client, logger)
		}
	}()
	<-started
	_ = shutdown(client, 5*time.Second)
	<-done
	received.mutex.Lock()
	defer received.mutex.Unlock()
	stats := client.Stats()
	if logs := uint64(len(received.logs)) + stats.DroppedLogs; logs != requests {
		t.Errorf("logs delivered or counted = %d, want %d", logs, requests)
	}
	if operations := uint64(received.spans) + stats.DroppedOperations; operations != requests {
		t.Errorf("operations delivered or counted = %d, want %d", operations, requests)
	}
}

func TestShutdownDeadlineStopsBackgroundWork(t *testing.T) {
	received := startBackend(t, func(configured *backend) { configured.block = make(chan struct{}) })
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	for range 1500 {
		operate(client, logger)
	}
	if err := shutdown(client, 200*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown = %v", err)
	}
	stats := client.Stats()
	if stats.DroppedLogs != 1500 || stats.DroppedOperations != 1500 {
		t.Errorf("stats = %+v", stats)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		stacks := make([]byte, 1<<20)
		stacks = stacks[:runtime.Stack(stacks, true)]
		running := bytes.Count(stacks, []byte("go.opentelemetry.io/otel/sdk"))
		connected := bytes.Count(stacks, []byte("internal/transport.(*http2Client)"))
		if running == 0 && connected == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("work continues after shutdown:\n%s", stacks)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if client.Stats() != stats {
		t.Fatalf("counts changed after shutdown: %+v, then %+v", stats, client.Stats())
	}
}

func TestTallyCountsEachRecordOnce(t *testing.T) {
	respond := func(target *tally) {
		reply := &collectorlogs.ExportLogsServiceResponse{PartialSuccess: &collectorlogs.ExportLogsPartialSuccess{RejectedLogRecords: 1}}
		invoker := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error { return nil }
		if err := target.observe(context.Background(), "", nil, reply, nil, invoker); err != nil {
			t.Fatal(err)
		}
	}
	failure := errors.New("partial success")
	for name, test := range map[string]struct {
		steps func(*tally)
		want  uint64
	}{
		"rejected":             {func(target *tally) { respond(target); target.finish(3, 0, failure); target.close() }, 1},
		"closed before reply":  {func(target *tally) { target.close(); respond(target); target.finish(3, 0, failure) }, 3},
		"closed before finish": {func(target *tally) { respond(target); target.close(); target.finish(3, 0, failure) }, 3},
		"failed":               {func(target *tally) { target.finish(3, 0, failure); target.close() }, 3},
	} {
		target := newTally(10, 0)
		target.admit(3, 0)
		target.begin()
		test.steps(target)
		if count := target.count(); count != test.want {
			t.Errorf("%s: dropped = %d, want %d", name, count, test.want)
		}
	}
}
