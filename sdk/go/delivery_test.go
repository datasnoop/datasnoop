package datasnoop

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"go.opentelemetry.io/otel"
	collectorlogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	logsv1 "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcev1 "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/grpc"
)

// backend receives the three signals. While block is open, exports wait for it.
type backend struct {
	address string
	block   chan struct{}
	reject  int64
	// metricDelay holds each measurement export after metricArrived is closed.
	metricDelay   time.Duration
	metricArrived chan struct{}
	arriveOnce    sync.Once

	mutex     sync.Mutex
	logs      []*logsv1.LogRecord
	resources []*resourcev1.Resource
	requests  []int
	points    map[string]float64
	spans     int
}

type traceService struct {
	collectortrace.UnimplementedTraceServiceServer
	*backend
}

type logService struct {
	collectorlogs.UnimplementedLogsServiceServer
	*backend
}

type metricService struct {
	collectormetrics.UnimplementedMetricsServiceServer
	*backend
}

func (backend *backend) wait(ctx context.Context) error {
	if backend.block == nil {
		return nil
	}
	select {
	case <-backend.block:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (service traceService) Export(ctx context.Context, request *collectortrace.ExportTraceServiceRequest) (*collectortrace.ExportTraceServiceResponse, error) {
	if err := service.wait(ctx); err != nil {
		return nil, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for _, group := range request.GetResourceSpans() {
		service.resources = append(service.resources, group.GetResource())
		for _, scope := range group.GetScopeSpans() {
			service.spans += len(scope.GetSpans())
		}
	}
	return &collectortrace.ExportTraceServiceResponse{}, nil
}

func (service logService) Export(ctx context.Context, request *collectorlogs.ExportLogsServiceRequest) (*collectorlogs.ExportLogsServiceResponse, error) {
	if err := service.wait(ctx); err != nil {
		return nil, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	count := 0
	for _, group := range request.GetResourceLogs() {
		service.resources = append(service.resources, group.GetResource())
		for _, scope := range group.GetScopeLogs() {
			count += len(scope.GetLogRecords())
			service.logs = append(service.logs, scope.GetLogRecords()...)
		}
	}
	service.requests = append(service.requests, count)
	response := &collectorlogs.ExportLogsServiceResponse{}
	if service.reject > 0 {
		response.PartialSuccess = &collectorlogs.ExportLogsPartialSuccess{RejectedLogRecords: service.reject, ErrorMessage: "rejected"}
	}
	return response, nil
}

func (service metricService) Export(ctx context.Context, request *collectormetrics.ExportMetricsServiceRequest) (*collectormetrics.ExportMetricsServiceResponse, error) {
	if service.metricArrived != nil {
		service.arriveOnce.Do(func() { close(service.metricArrived) })
		time.Sleep(service.metricDelay)
	}
	if err := service.wait(ctx); err != nil {
		return nil, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for _, group := range request.GetResourceMetrics() {
		service.resources = append(service.resources, group.GetResource())
		for _, scope := range group.GetScopeMetrics() {
			for _, metric := range scope.GetMetrics() {
				for _, point := range metric.GetGauge().GetDataPoints() {
					service.points[metric.GetName()+" "+metric.GetUnit()] = point.GetAsDouble()
				}
			}
		}
	}
	return &collectormetrics.ExportMetricsServiceResponse{}, nil
}

func startBackend(t *testing.T, configure func(*backend)) *backend {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	received := &backend{address: listener.Addr().String(), points: map[string]float64{}}
	if configure != nil {
		configure(received)
	}
	server := grpc.NewServer()
	collectortrace.RegisterTraceServiceServer(server, traceService{backend: received})
	collectorlogs.RegisterLogsServiceServer(server, logService{backend: received})
	collectormetrics.RegisterMetricsServiceServer(server, metricService{backend: received})
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	return received
}

func testClient(t *testing.T, address string, change func(*settings)) *Client {
	t.Helper()
	previous := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	chosen := defaultSettings()
	if change != nil {
		change(&chosen)
	}
	client, err := bootstrap(context.Background(), Config{ServiceName: "checkout", Endpoint: "http://" + address, Token: "test-token"}, chosen)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func shutdown(client *Client, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return client.Shutdown(ctx)
}

func attributesOf(values []*commonv1.KeyValue) map[string]string {
	found := map[string]string{}
	for _, pair := range values {
		switch value := pair.GetValue().GetValue().(type) {
		case *commonv1.AnyValue_StringValue:
			found[pair.GetKey()] = value.StringValue
		default:
			found[pair.GetKey()] = strings.TrimSpace(pair.GetValue().String())
		}
	}
	return found
}

func operate(client *Client, logger *slog.Logger) {
	handler := HTTP(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		logger.ErrorContext(request.Context(), "payment failed", "attempt", 2)
		writer.WriteHeader(http.StatusInternalServerError)
	}), nil)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/orders", nil))
}

func TestDeliveryCarriesLogsAndMeasurementsWithOneIdentity(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	operate(client, logger)
	logger.Warn("background maintenance")
	time.Sleep(100 * time.Millisecond)
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 2 || received.spans != 1 {
		t.Fatalf("logs = %v, spans = %d", received.logs, received.spans)
	}
	request, background := received.logs[0], received.logs[1]
	if request.GetSeverityText() != "ERROR" || request.GetSeverityNumber() != 17 || request.GetBody().GetStringValue() != "payment failed" || len(request.GetTraceId()) != 16 || len(request.GetSpanId()) != 8 || request.GetTimeUnixNano() == 0 {
		t.Fatalf("request log = %v", request)
	}
	if background.GetSeverityText() != "WARN" || len(background.GetTraceId()) != 0 || len(background.GetSpanId()) != 0 {
		t.Fatalf("background log = %v", background)
	}
	hostname, _ := os.Hostname()
	for _, resource := range received.resources {
		identity := attributesOf(resource.GetAttributes())
		if len(identity) != 4 || identity["service.name"] != "checkout" || identity["host.id"] != hostname || identity["host.name"] != hostname || identity["datasnoop.source.role"] != "monitored-service" {
			t.Fatalf("resource = %v", identity)
		}
	}
	for _, name := range []string{"system.memory.utilization 1", "system.memory.usage By", "system.filesystem.utilization 1"} {
		if _, found := received.points[name]; !found && newHostSampler().sample() != nil {
			t.Fatalf("measurement %q missing from %v", name, received.points)
		}
	}
}

func TestDeliveryCollectsPeriodically(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, func(chosen *settings) { chosen.hostInterval = 20 * time.Millisecond })
	defer shutdown(client, 5*time.Second)
	deadline := time.Now().Add(5 * time.Second)
	for {
		received.mutex.Lock()
		count := len(received.points)
		received.mutex.Unlock()
		if count > 0 || newHostSampler().sample() == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no measurement was delivered before shutdown")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestLogHandlerAdaptsContentToIngestionLimits(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	var local strings.Builder
	logger := slog.New(client.LogHandler(slog.NewTextHandler(&local, nil)))
	long := strings.Repeat("é", maxValueBytes)

	logger.With("service.part", "cart").WithGroup("order").Info("grouped", "id", 42, slog.Group("payment", "ok", true, "note", ""), "missing", nil, "error", errors.New("declined"))
	logger.Info(strings.Repeat("€", maxMessageBytes), "long", long, "nul", "a\x00b", strings.Repeat("k", 200), 1)
	logger.Info("", "empty", "")
	many := []any{}
	for index := range 100 {
		many = append(many, "key"+strings.Repeat("x", index), index)
	}
	logger.Info("many", many...)
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 4 {
		t.Fatalf("logs = %d", len(received.logs))
	}
	grouped := attributesOf(received.logs[0].GetAttributes())
	if len(grouped) != 4 || grouped["service.part"] != "cart" || grouped["order.error"] != "declined" || grouped["order.id"] == "" || grouped["order.payment.ok"] == "" {
		t.Fatalf("grouped attributes = %v", grouped)
	}
	message := received.logs[1].GetBody().GetStringValue()
	bounded := attributesOf(received.logs[1].GetAttributes())
	if len(message) > maxMessageBytes || len(message) < maxMessageBytes-3 || !utf8.ValidString(message) || bounded[truncatedKey] == "" || bounded["nul"] != "a\uFFFDb" || len(bounded["long"]) != maxValueBytes || bounded[strings.Repeat("k", maxKeyBytes)] == "" {
		t.Fatalf("bounded record: message = %d bytes, long = %d bytes", len(message), len(bounded["long"]))
	}
	if empty := received.logs[2]; empty.GetBody().GetStringValue() != emptyMessage || len(empty.GetAttributes()) != 0 {
		t.Fatalf("empty record = %v", empty)
	}
	limited := attributesOf(received.logs[3].GetAttributes())
	if len(limited) != maxAttributes || limited[truncatedKey] == "" {
		t.Fatalf("attribute count = %d", len(limited))
	}
	if !strings.Contains(local.String(), long) || strings.Contains(local.String(), truncatedKey) {
		t.Fatal("the local log output was changed")
	}
}

func TestDeliverySplitsLargeLogBatches(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	values := []any{}
	for index := range 60 {
		values = append(values, "key"+strings.Repeat("x", index), strings.Repeat("v", maxValueBytes))
	}
	for range 30 {
		logger.Info("large", values...)
	}
	if err := shutdown(client, 10*time.Second); err != nil {
		t.Fatal(err)
	}

	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 30 || len(received.requests) < 3 {
		t.Fatalf("logs = %d in requests %v", len(received.logs), received.requests)
	}
}

func TestDeliveryCountsRejectedRecords(t *testing.T) {
	received := startBackend(t, func(configured *backend) { configured.reject = 1 })
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	logger.Info("one")
	logger.Info("two")
	if err := shutdown(client, 5*time.Second); err == nil {
		t.Fatal("shutdown did not report the rejected record")
	}
	if stats := client.Stats(); stats.DroppedLogs != 1 || stats.DroppedOperations != 0 {
		t.Fatalf("stats = %+v", stats)
	}
}

// An application may make the SDK handler its default, which the log package
// also writes to. A delivery error must not be exported as a log.
func TestDeliveryErrorsAreNotExportedAsLogs(t *testing.T) {
	received := startBackend(t, func(configured *backend) { configured.reject = 1 })
	client := testClient(t, received.address, nil)
	previous, writer, flags := slog.Default(), log.Writer(), log.Flags()
	t.Cleanup(func() {
		slog.SetDefault(previous)
		log.SetOutput(writer)
		log.SetFlags(flags)
	})
	slog.SetDefault(slog.New(client.LogHandler(nil)))

	slog.Info("one")
	// The rejection of a periodic export makes the batch processor report an error.
	time.Sleep(1500 * time.Millisecond)
	_ = shutdown(client, 5*time.Second)

	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != 1 {
		t.Fatalf("exported logs = %v", received.logs)
	}
}

// A saturated or unreachable backend must not block the application, and every
// record that was not delivered is counted.
func TestDeliveryDropsAndCountsWithoutBlocking(t *testing.T) {
	for name, address := range map[string]func(*testing.T) string{
		"blocked": func(t *testing.T) string {
			return startBackend(t, func(configured *backend) { configured.block = make(chan struct{}) }).address
		},
		"unavailable": func(t *testing.T) string {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			_ = listener.Close()
			return listener.Addr().String()
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := testClient(t, address(t), func(chosen *settings) { chosen.queueCapacity = 4 })
			logger := slog.New(client.LogHandler(nil))
			started := time.Now()
			for range 20 {
				operate(client, logger)
			}
			if elapsed := time.Since(started); elapsed > time.Second {
				t.Fatalf("application was blocked for %s", elapsed)
			}
			if stats := client.Stats(); stats.DroppedLogs != 16 || stats.DroppedOperations != 16 {
				t.Fatalf("stats before shutdown = %+v", stats)
			}
			started = time.Now()
			if err := shutdown(client, 500*time.Millisecond); err == nil {
				t.Fatal("shutdown reported success")
			}
			if elapsed := time.Since(started); elapsed > 2*time.Second {
				t.Fatalf("shutdown took %s", elapsed)
			}
			stats := client.Stats()
			if stats.DroppedLogs != 20 || stats.DroppedOperations != 20 || (stats.DroppedMeasurements == 0 && newHostSampler().sample() != nil) {
				t.Fatalf("stats = %+v", stats)
			}
		})
	}
}

func TestSecondShutdownSucceeds(t *testing.T) {
	client := testClient(t, startBackend(t, nil).address, nil)
	for range 2 {
		if err := shutdown(client, 5*time.Second); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLogHandlerSendsStandardSeverities(t *testing.T) {
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	logger := slog.New(client.LogHandler(nil))
	want := []struct {
		level            slog.Level
		severity, custom string
	}{
		{slog.LevelDebug - 4, "DEBUG", "DEBUG-4"}, {slog.LevelDebug, "DEBUG", ""}, {slog.LevelDebug + 1, "DEBUG", "DEBUG+1"},
		{slog.LevelInfo, "INFO", ""}, {slog.LevelInfo + 2, "INFO", "INFO+2"}, {slog.LevelWarn, "WARN", ""},
		{slog.LevelError, "ERROR", ""}, {slog.LevelError + 4, "ERROR", "ERROR+4"},
	}
	for _, test := range want {
		logger.Log(context.Background(), test.level, "leveled")
	}
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.logs) != len(want) {
		t.Fatalf("logs = %d", len(received.logs))
	}
	for index, test := range want {
		record := received.logs[index]
		if custom := attributesOf(record.GetAttributes())[levelKey]; record.GetSeverityText() != test.severity || custom != test.custom {
			t.Errorf("level %s: severity = %s, original = %q", test.level, record.GetSeverityText(), custom)
		}
	}
}

func TestEnvironmentVariableNamesOnlyTheEnvironment(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "deployment.environment.name=staging,service.name=other,host.id=other,datasnoop.source.role=other")
	t.Setenv("OTEL_SERVICE_NAME", "other")
	received := startBackend(t, nil)
	client := testClient(t, received.address, nil)
	operate(client, slog.New(client.LogHandler(nil)))
	if err := shutdown(client, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	hostname, _ := os.Hostname()
	signals := 2
	if newHostSampler().sample() != nil {
		signals = 3
	}
	received.mutex.Lock()
	defer received.mutex.Unlock()
	if len(received.resources) != signals {
		t.Fatalf("resources = %d, want %d", len(received.resources), signals)
	}
	for _, resource := range received.resources {
		identity := attributesOf(resource.GetAttributes())
		if identity["deployment.environment.name"] != "staging" || identity["service.name"] != "checkout" || identity["host.id"] != hostname || identity["datasnoop.source.role"] != "monitored-service" {
			t.Fatalf("resource = %v", identity)
		}
	}
}
