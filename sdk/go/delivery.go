package datasnoop

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel/attribute"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	collectorlogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
)

// maxLogBatchBytes keeps a log export below the 4 MiB message limit of ingestion.
const maxLogBatchBytes = 3 << 20

// Stats counts the records that the SDK did not deliver, because of its queue
// limits, failed exports or rejection by DataSnoop.
type Stats struct {
	DroppedOperations, DroppedLogs, DroppedMeasurements uint64
}

// Stats returns the counts since Bootstrap.
func (client *Client) Stats() Stats {
	if client == nil || client.traces == nil {
		return Stats{}
	}
	return Stats{DroppedOperations: client.operations.count(), DroppedLogs: client.records.count(), DroppedMeasurements: client.measurements.count()}
}

// tally bounds the pending records of one signal and counts the dropped ones.
// The batch processors discard silently when full, so their queues are never
// allowed to fill.
type tally struct {
	mutex             sync.Mutex
	capacity, pending int
	dropped           uint64
	delivered, closed bool
}

func newTally(capacity int) *tally { return &tally{capacity: capacity} }

func (tally *tally) admit(records int) bool {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	if tally.closed || records > tally.capacity-tally.pending {
		tally.dropped += uint64(records)
		return false
	}
	tally.pending += records
	return true
}

// begin starts one export. Exports of a signal never run concurrently.
func (tally *tally) begin() {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	tally.delivered = false
}

// finish releases the records of an export. A delivered export returns an error
// only for rejected records, which observe has already counted.
func (tally *tally) finish(records int, err error) {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	if tally.closed {
		return
	}
	tally.pending = max(0, tally.pending-records)
	if err != nil && !tally.delivered {
		tally.dropped += uint64(records)
	}
}

// close counts what is still pending as dropped.
func (tally *tally) close() {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	if !tally.closed {
		tally.closed = true
		tally.dropped += uint64(tally.pending)
		tally.pending = 0
	}
}

func (tally *tally) count() uint64 {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	return tally.dropped
}

// observe reads the partial success of each accepted export.
func (tally *tally) observe(ctx context.Context, method string, request, reply any, connection *grpc.ClientConn, invoker grpc.UnaryInvoker, options ...grpc.CallOption) error {
	if err := invoker(ctx, method, request, reply, connection, options...); err != nil {
		return err
	}
	var rejected int64
	switch response := reply.(type) {
	case *collectortrace.ExportTraceServiceResponse:
		rejected = response.GetPartialSuccess().GetRejectedSpans()
	case *collectorlogs.ExportLogsServiceResponse:
		rejected = response.GetPartialSuccess().GetRejectedLogRecords()
	case *collectormetrics.ExportMetricsServiceResponse:
		rejected = response.GetPartialSuccess().GetRejectedDataPoints()
	}
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	tally.delivered = true
	tally.dropped += uint64(max(0, rejected))
	return nil
}

type spanAdmission struct {
	sdktrace.SpanProcessor
	tally *tally
}

func (processor *spanAdmission) OnEnd(span sdktrace.ReadOnlySpan) {
	if span.SpanContext().IsSampled() && processor.tally.admit(1) {
		processor.SpanProcessor.OnEnd(span)
	}
}

type spanDelivery struct {
	sdktrace.SpanExporter
	tally *tally
}

func (exporter *spanDelivery) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	exporter.tally.begin()
	err := exporter.SpanExporter.ExportSpans(ctx, spans)
	exporter.tally.finish(len(spans), err)
	return err
}

type logAdmission struct {
	sdklog.Processor
	tally *tally
}

func (processor *logAdmission) OnEmit(ctx context.Context, record *sdklog.Record) error {
	if !processor.tally.admit(1) {
		return nil
	}
	return processor.Processor.OnEmit(ctx, record)
}

type logDelivery struct {
	sdklog.Exporter
	tally *tally
}

// Export splits records into messages that ingestion accepts.
func (exporter *logDelivery) Export(ctx context.Context, records []sdklog.Record) error {
	var failure error
	for start := 0; start < len(records); {
		end, size := start, 0
		for end < len(records) {
			next := recordBytes(&records[end])
			if end > start && size+next > maxLogBatchBytes {
				break
			}
			size += next
			end++
		}
		exporter.tally.begin()
		err := exporter.Exporter.Export(ctx, records[start:end])
		exporter.tally.finish(end-start, err)
		if err != nil {
			failure = err
		}
		start = end
	}
	return failure
}

// recordBytes estimates the encoded size of a record, rounding up.
func recordBytes(record *sdklog.Record) int {
	const overhead = 32
	size := 4*overhead + len(record.Body().AsString())
	record.WalkAttributes(func(pair attribute.KeyValue) bool {
		size += overhead + len(pair.Key) + len(pair.Value.String())
		return true
	})
	return size
}

type metricDelivery struct {
	sdkmetric.Exporter
	tally *tally
}

func (exporter *metricDelivery) Export(ctx context.Context, metrics *metricdata.ResourceMetrics) error {
	points := 0
	for _, scope := range metrics.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if gauge, ok := metric.Data.(metricdata.Gauge[float64]); ok {
				points += len(gauge.DataPoints)
			}
		}
	}
	// Ingestion refuses a request without any measurement.
	if points == 0 {
		return nil
	}
	if !exporter.tally.admit(points) {
		return nil
	}
	exporter.tally.begin()
	err := exporter.Exporter.Export(ctx, metrics)
	exporter.tally.finish(points, err)
	return err
}
