//go:build e2e

package e2e

import (
	"encoding/binary"
	"time"

	collectorlogsv1 "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetricsv1 "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	logsv1 "go.opentelemetry.io/proto/otlp/logs/v1"
	metricsv1 "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcev1 "go.opentelemetry.io/proto/otlp/resource/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding/gzip"
)

func attribute(key, value string) *commonv1.KeyValue {
	return &commonv1.KeyValue{Key: key, Value: &commonv1.AnyValue{Value: &commonv1.AnyValue_StringValue{StringValue: value}}}
}

// resource describes the checkout service in production, on a host unless host
// is empty.
func resource(host string) *resourcev1.Resource {
	attributes := []*commonv1.KeyValue{attribute("service.name", "checkout"), attribute("deployment.environment.name", "production"), attribute("datasnoop.source.role", "monitored-service")}
	if host != "" {
		attributes = append(attributes, attribute("host.id", host), attribute("host.name", host+"-name"))
	}
	return &resourcev1.Resource{Attributes: attributes}
}

func traceID(index int) []byte { return binary.BigEndian.AppendUint64(make([]byte, 8), uint64(index)) }
func spanID(index int) []byte  { return binary.BigEndian.AppendUint64(nil, uint64(index)) }

func span(index int, route string, status int64, startedAt time.Time, duration time.Duration, attributes ...*commonv1.KeyValue) *tracev1.Span {
	attributes = append(attributes, attribute("http.request.method", "GET"), attribute("http.route", route),
		&commonv1.KeyValue{Key: "http.response.status_code", Value: &commonv1.AnyValue{Value: &commonv1.AnyValue_IntValue{IntValue: status}}})
	return &tracev1.Span{TraceId: traceID(index), SpanId: spanID(index), Kind: tracev1.Span_SPAN_KIND_SERVER, StartTimeUnixNano: uint64(startedAt.UnixNano()), EndTimeUnixNano: uint64(startedAt.Add(duration).UnixNano()), Attributes: attributes}
}

// logRecord belongs to the operation with the same index, or to none when
// index is zero.
func logRecord(index int, message, severity string, at time.Time, attributes ...*commonv1.KeyValue) *logsv1.LogRecord {
	record := &logsv1.LogRecord{TimeUnixNano: uint64(at.UnixNano()), SeverityText: severity, Body: attribute("", message).Value, Attributes: attributes}
	if index != 0 {
		record.TraceId, record.SpanId = traceID(index), spanID(index)
	}
	return record
}

func (server *server) sendSpans(host string, spans ...*tracev1.Span) {
	server.t.Helper()
	response, err := collectortracev1.NewTraceServiceClient(server.telemetry).Export(withToken(ingestionToken), &collectortracev1.ExportTraceServiceRequest{
		ResourceSpans: []*tracev1.ResourceSpans{{Resource: resource(host), ScopeSpans: []*tracev1.ScopeSpans{{Spans: spans}}}},
	}, grpc.UseCompressor(gzip.Name))
	if err != nil || response.GetPartialSuccess().GetRejectedSpans() != 0 {
		server.t.Fatalf("send spans: response = %v, err = %v", response, err)
	}
}

// sendLogs returns the number of rejected records.
func (server *server) sendLogs(records ...*logsv1.LogRecord) (int64, error) {
	response, err := collectorlogsv1.NewLogsServiceClient(server.telemetry).Export(withToken(ingestionToken), &collectorlogsv1.ExportLogsServiceRequest{
		ResourceLogs: []*logsv1.ResourceLogs{{Resource: resource(""), ScopeLogs: []*logsv1.ScopeLogs{{LogRecords: records}}}},
	})
	return response.GetPartialSuccess().GetRejectedLogRecords(), err
}

func (server *server) sendCPU(host string, at time.Time, value float64) {
	server.t.Helper()
	server.sendCPUFrom(resource(host), at, value)
}

func (server *server) sendCPUFrom(source *resourcev1.Resource, at time.Time, value float64) {
	server.t.Helper()
	response, err := collectormetricsv1.NewMetricsServiceClient(server.telemetry).Export(withToken(ingestionToken), &collectormetricsv1.ExportMetricsServiceRequest{
		ResourceMetrics: []*metricsv1.ResourceMetrics{{Resource: source, ScopeMetrics: []*metricsv1.ScopeMetrics{{Metrics: []*metricsv1.Metric{{
			Name: "system.cpu.utilization", Unit: "1",
			Data: &metricsv1.Metric_Gauge{Gauge: &metricsv1.Gauge{DataPoints: []*metricsv1.NumberDataPoint{{TimeUnixNano: uint64(at.UnixNano()), Value: &metricsv1.NumberDataPoint_AsDouble{AsDouble: value}}}}},
		}}}}}},
	})
	if err != nil || response.GetPartialSuccess().GetRejectedDataPoints() != 0 {
		server.t.Fatalf("send measurement: response = %v, err = %v", response, err)
	}
}
