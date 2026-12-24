package otlp_test

import (
	"testing"

	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion/otlp"
	"github.com/datasnoop/datasnoop/apps/api/internal/telemetry"
	collectorlogsv1 "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	logsv1 "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcev1 "go.opentelemetry.io/proto/otlp/resource/v1"
)

func text(value string) *commonv1.AnyValue {
	return &commonv1.AnyValue{Value: &commonv1.AnyValue_StringValue{StringValue: value}}
}

func TestNormalizeRejectsOnlyRecordsWithUnstorableText(t *testing.T) {
	t.Parallel()
	record := func(change func(*logsv1.LogRecord)) *logsv1.LogRecord {
		value := &logsv1.LogRecord{TimeUnixNano: 1, SeverityText: "ERROR", Body: text("failed"), Attributes: []*commonv1.KeyValue{{Key: "order.id", Value: text("42")}}}
		change(value)
		return value
	}
	request := &collectorlogsv1.ExportLogsServiceRequest{ResourceLogs: []*logsv1.ResourceLogs{{
		Resource: &resourcev1.Resource{Attributes: []*commonv1.KeyValue{{Key: "service.name", Value: text("checkout")}}},
		ScopeLogs: []*logsv1.ScopeLogs{{LogRecords: []*logsv1.LogRecord{
			record(func(*logsv1.LogRecord) {}),
			record(func(value *logsv1.LogRecord) { value.Body = text("a\x00b") }),
			record(func(value *logsv1.LogRecord) { value.SeverityText = "ERROR\x00" }),
			record(func(value *logsv1.LogRecord) { value.Attributes[0].Value = text("4\x002") }),
			record(func(value *logsv1.LogRecord) { value.Attributes[0].Key = "order\x00id" }),
			record(func(value *logsv1.LogRecord) {
				value.Attributes[0].Value = &commonv1.AnyValue{Value: &commonv1.AnyValue_BytesValue{BytesValue: []byte{'a', 0}}}
			}),
		}}},
	}}}
	result := otlp.NormalizeLogs(request)
	if len(result.Batch.Logs) != 1 || result.Rejected != 5 || result.Reasons[otlp.ReasonInvalidAttribute] != 5 {
		t.Fatalf("result = %#v", result)
	}
	if attributes := result.Batch.Logs[0].Attributes; len(attributes) != 1 || attributes[0] != (telemetry.Attribute{Key: "order.id", Value: "42"}) {
		t.Fatalf("attributes = %#v", attributes)
	}
}

func TestNormalizeRejectsEveryRecordOfUnstorableResource(t *testing.T) {
	t.Parallel()
	result := otlp.NormalizeLogs(&collectorlogsv1.ExportLogsServiceRequest{ResourceLogs: []*logsv1.ResourceLogs{{
		Resource:  &resourcev1.Resource{Attributes: []*commonv1.KeyValue{{Key: "service.name", Value: text("checkout")}, {Key: "host.name", Value: text("web\x00")}}},
		ScopeLogs: []*logsv1.ScopeLogs{{LogRecords: []*logsv1.LogRecord{{TimeUnixNano: 1, Body: text("failed")}}}},
	}}})
	if len(result.Batch.Logs) != 0 || result.Reasons[otlp.ReasonInvalidAttribute] != 1 {
		t.Fatalf("result = %#v", result)
	}
}
