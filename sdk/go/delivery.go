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

// maxQueuedLogBytes bounds the content of the logs that wait for delivery.
const maxQueuedLogBytes = 16 << 20

// Stats counts the records whose delivery was not confirmed, because of the
// queue limits, failed exports, rejection by DataSnoop or shutdown.
type Stats struct {
	DroppedOperations, DroppedLogs, DroppedMeasurements uint64
}

// Stats returns the counts since Bootstrap.
func (client *Client) Stats() Stats {
	if client == nil || client.spans == nil {
		return Stats{}
	}
	return Stats{DroppedOperations: client.operations.count(), DroppedLogs: client.records.count(), DroppedMeasurements: client.measurements.count()}
}

// tally bounds the pending records of one signal and counts the dropped ones.
// The batch processors discard silently when full, so their queues are never
// allowed to fill.
type tally struct {
	mutex                  sync.Mutex
	capacity, byteCapacity int
	pending, pendingBytes  int
	dropped                uint64
	// delivered and rejected describe the export in progress.
	delivered, closed bool
	rejected          int
}

func newTally(capacity, byteCapacity int) *tally {
	return &tally{capacity: capacity, byteCapacity: byteCapacity}
}

func (tally *tally) admit(records, bytes int) bool {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	if tally.closed || records > tally.capacity-tally.pending || bytes > tally.byteCapacity-tally.pendingBytes {
		tally.dropped += uint64(records)
		return false
	}
	tally.pending += records
	tally.pendingBytes += bytes
	return true
}

// begin starts one export. Exports of a signal never run concurrently.
func (tally *tally) begin() {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	tally.delivered, tally.rejected = false, 0
}

// finish releases the records of an export. A delivered export returns an error
// only for its rejected records.
func (tally *tally) finish(records, bytes int, err error) {
	tally.mutex.Lock()
	defer tally.mutex.Unlock()
	if tally.closed {
		return
	}
	tally.pending -= records
	tally.pendingBytes -= bytes
	if tally.delivered {
		tally.dropped += uint64(min(tally.rejected, records))
	} else if err != nil {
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
		tally.pending, tally.pendingBytes = 0, 0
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
	tally.delivered, tally.rejected = true, int(max(0, rejected))
	return nil
}

// exportContext keeps the deadline of an export but not its cancellation, because
// the periodic reader cancels an export in progress when it shuts down. The
// export stops when the lifetime of the client ends.
func exportContext(ctx, lifetime context.Context) (context.Context, context.CancelFunc) {
	detached, cancel := context.WithCancel(context.WithoutCancel(ctx))
	release := context.AfterFunc(lifetime, cancel)
	stop := func() {
		release()
		cancel()
	}
	deadline, bounded := ctx.Deadline()
	if !bounded {
		return detached, stop
	}
	limited, expire := context.WithDeadline(detached, deadline)
	return limited, func() {
		expire()
		stop()
	}
}

type spanAdmission struct {
	sdktrace.SpanProcessor
	tally *tally
}

func (processor *spanAdmission) OnEnd(span sdktrace.ReadOnlySpan) {
	if span.SpanContext().IsSampled() && processor.tally.admit(1, 0) {
		processor.SpanProcessor.OnEnd(span)
	}
}

type spanDelivery struct {
	sdktrace.SpanExporter
	tally    *tally
	lifetime context.Context
}

func (exporter *spanDelivery) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	ctx, cancel := exportContext(ctx, exporter.lifetime)
	defer cancel()
	exporter.tally.begin()
	err := exporter.SpanExporter.ExportSpans(ctx, spans)
	exporter.tally.finish(len(spans), 0, err)
	return err
}

type logAdmission struct {
	sdklog.Processor
	tally *tally
}

func (processor *logAdmission) OnEmit(ctx context.Context, record *sdklog.Record) error {
	if !processor.tally.admit(1, recordBytes(record)) {
		return nil
	}
	return processor.Processor.OnEmit(ctx, record)
}

type logDelivery struct {
	sdklog.Exporter
	tally    *tally
	lifetime context.Context
}

// Export splits records into messages that ingestion accepts.
func (exporter *logDelivery) Export(ctx context.Context, records []sdklog.Record) error {
	ctx, cancel := exportContext(ctx, exporter.lifetime)
	defer cancel()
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
		exporter.tally.finish(end-start, size, err)
		if err != nil {
			failure = err
		}
		start = end
	}
	return failure
}

// recordBytes estimates the encoded size of a record, rounding up. Admission and
// delivery must get the same result, so it depends only on the record content.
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
	tally    *tally
	lifetime context.Context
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
	if !exporter.tally.admit(points, 0) {
		return nil
	}
	ctx, cancel := exportContext(ctx, exporter.lifetime)
	defer cancel()
	exporter.tally.begin()
	err := exporter.Exporter.Export(ctx, metrics)
	exporter.tally.finish(points, 0, err)
	return err
}
