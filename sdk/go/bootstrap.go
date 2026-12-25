package datasnoop

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// Config identifies the application and the DataSnoop installation it reports to.
type Config struct {
	ServiceName string
	Endpoint    string
	Token       string
}

// Client delivers the operations, logs and host measurements of an application.
type Client struct {
	spans   sdktrace.SpanProcessor
	logs    sdklog.Processor
	metrics *sdkmetric.MeterProvider
	logger  otellog.Logger

	operations, records, measurements *tally

	// abandon ends the lifetime of every export.
	abandon context.CancelFunc
	stop    sync.Once
	stopped error
}

type settings struct {
	queueCapacity int
	hostInterval  time.Duration
	sampler       *hostSampler
}

func defaultSettings() settings {
	return settings{queueCapacity: 2048, hostInterval: 15 * time.Second, sampler: newHostSampler()}
}

// Bootstrap prepares delivery to DataSnoop and starts collecting host
// measurements. Call Shutdown to stop collection and flush what is queued.
func Bootstrap(ctx context.Context, config Config) (*Client, error) {
	return bootstrap(ctx, config, defaultSettings())
}

func bootstrap(ctx context.Context, config Config, settings settings) (*Client, error) {
	endpoint, err := validateConfig(config)
	if err != nil {
		return nil, err
	}
	client := &Client{
		operations:   newTally(settings.queueCapacity, 0),
		records:      newTally(settings.queueCapacity, maxQueuedLogBytes),
		measurements: newTally(math.MaxInt, 0),
	}
	lifetime, abandon := context.WithCancel(context.Background())
	client.abandon = abandon
	headers := map[string]string{"x-datasnoop-token": config.Token}
	transport := transportCredentials(endpoint)

	traceExporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(endpoint.Host), otlptracegrpc.WithTLSCredentials(transport), otlptracegrpc.WithHeaders(headers),
		otlptracegrpc.WithDialOption(grpc.WithUnaryInterceptor(client.operations.observe)))
	if err != nil {
		return nil, fmt.Errorf("create operation exporter: %w", err)
	}
	logExporter, err := otlploggrpc.New(ctx, otlploggrpc.WithEndpoint(endpoint.Host), otlploggrpc.WithTLSCredentials(transport), otlploggrpc.WithHeaders(headers),
		otlploggrpc.WithDialOption(grpc.WithUnaryInterceptor(client.records.observe)))
	if err != nil {
		_ = traceExporter.Shutdown(ctx)
		return nil, fmt.Errorf("create log exporter: %w", err)
	}
	metricExporter, err := otlpmetricgrpc.New(ctx, otlpmetricgrpc.WithEndpoint(endpoint.Host), otlpmetricgrpc.WithTLSCredentials(transport), otlpmetricgrpc.WithHeaders(headers),
		otlpmetricgrpc.WithDialOption(grpc.WithUnaryInterceptor(client.measurements.observe)))
	if err != nil {
		_ = errors.Join(traceExporter.Shutdown(ctx), logExporter.Shutdown(ctx))
		return nil, fmt.Errorf("create measurement exporter: %w", err)
	}

	// The default handler writes through the log package, which reaches the
	// application's default slog handler. Delivery errors would then be exported
	// as logs and feed themselves.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) { fmt.Fprintln(os.Stderr, "DataSnoop:", err) }))

	identity := hostResource(config.ServiceName)
	client.spans = &spanAdmission{
		SpanProcessor: sdktrace.NewBatchSpanProcessor(&spanDelivery{SpanExporter: traceExporter, tally: client.operations, lifetime: lifetime},
			sdktrace.WithMaxQueueSize(settings.queueCapacity), sdktrace.WithMaxExportBatchSize(min(512, settings.queueCapacity))),
		tally: client.operations,
	}
	client.logs = &logAdmission{
		Processor: sdklog.NewBatchProcessor(&logDelivery{Exporter: logExporter, tally: client.records, lifetime: lifetime},
			sdklog.WithMaxQueueSize(settings.queueCapacity), sdklog.WithExportMaxBatchSize(min(512, settings.queueCapacity))),
		tally: client.records,
	}
	// These two providers are never shut down: a stopped provider ignores records
	// before admission can count them. Shutdown stops their processors instead.
	client.logger = sdklog.NewLoggerProvider(sdklog.WithResource(identity), sdklog.WithProcessor(client.logs)).Logger("datasnoop/slog")
	traces := sdktrace.NewTracerProvider(sdktrace.WithResource(identity), sdktrace.WithSpanProcessor(client.spans))
	client.metrics = sdkmetric.NewMeterProvider(sdkmetric.WithResource(identity), sdkmetric.WithReader(sdkmetric.NewPeriodicReader(
		&metricDelivery{Exporter: metricExporter, tally: client.measurements, lifetime: lifetime}, sdkmetric.WithInterval(settings.hostInterval))))
	if err := settings.sampler.register(client.metrics.Meter("datasnoop/host")); err != nil {
		_ = client.Shutdown(ctx)
		return nil, fmt.Errorf("collect host measurements: %w", err)
	}
	otel.SetTracerProvider(traces)
	return client, nil
}

// hostResource is the identity shared by every signal of an application.
func hostResource(serviceName string) *resource.Resource {
	hostname, err := os.Hostname()
	if err != nil || strings.TrimSpace(hostname) == "" {
		hostname = "unknown-host"
	}
	hostname, _ = truncate(hostname, maxKeyBytes)
	return resource.NewWithAttributes("", semconv.ServiceName(serviceName), semconv.HostID(hostname), semconv.HostName(hostname), attribute.String("datasnoop.source.role", "monitored-service"))
}

// Shutdown flushes queued telemetry until the context ends. It reports an error
// when the flush did not finish or lost a record; Stats also has earlier losses.
// Later calls return the result of the first.
func (client *Client) Shutdown(ctx context.Context) error {
	if client == nil || client.spans == nil {
		return nil
	}
	client.stop.Do(func() { client.stopped = client.flush(ctx) })
	return client.stopped
}

func (client *Client) flush(ctx context.Context) error {
	before := client.Stats()
	shutdowns := []func(context.Context) error{client.spans.Shutdown, client.logs.Shutdown, client.metrics.Shutdown}
	results := make(chan error, len(shutdowns))
	for _, shutdown := range shutdowns {
		go func() { results <- shutdown(ctx) }()
	}
	var failures []error
	for range shutdowns {
		select {
		case err := <-results:
			failures = append(failures, err)
		case <-ctx.Done():
			failures = append(failures, ctx.Err())
		}
	}
	client.operations.close()
	client.records.close()
	client.measurements.close()
	client.abandon()
	if err := errors.Join(failures...); err != nil {
		return err
	}
	if client.Stats() != before {
		return errors.New("DataSnoop could not deliver all queued telemetry")
	}
	return nil
}

// transportCredentials is always passed to the exporter, because explicit
// credentials override any OTEL_EXPORTER_OTLP_* transport setting in the environment.
func transportCredentials(endpoint *url.URL) credentials.TransportCredentials {
	if endpoint.Scheme == "http" {
		return insecure.NewCredentials()
	}
	return credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
}

func validateConfig(config Config) (*url.URL, error) {
	if strings.TrimSpace(config.ServiceName) == "" {
		return nil, errors.New("DataSnoop service name is required")
	}
	if len(config.ServiceName) > maxKeyBytes {
		return nil, fmt.Errorf("DataSnoop service name must have at most %d bytes", maxKeyBytes)
	}
	if clean(config.ServiceName) != config.ServiceName {
		return nil, errors.New("DataSnoop service name must be valid UTF-8 without NUL characters")
	}
	if strings.TrimSpace(config.Token) == "" {
		return nil, errors.New("DataSnoop credential is required")
	}
	parsed, err := url.Parse(config.Endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("DataSnoop endpoint must be an absolute http or https URL")
	}
	return parsed, nil
}
