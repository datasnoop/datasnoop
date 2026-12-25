package datasnoop

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	otellog "go.opentelemetry.io/otel/log"
)

// Limits of the DataSnoop ingestion contract. A record that exceeds them is
// rejected as a whole, so the SDK adapts it before export.
const (
	maxAttributes   = 64
	maxKeyBytes     = 128
	maxValueBytes   = 4096
	maxMessageBytes = 16 * 1024

	truncatedKey = "datasnoop.truncated"
	emptyMessage = "(empty message)"
)

// LogHandler returns a slog handler that delivers records to DataSnoop and then
// passes them unchanged to next, which may be nil. Log with the request context,
// as with InfoContext, to correlate a record with its operation.
func (client *Client) LogHandler(next slog.Handler) slog.Handler {
	handler := &logHandler{next: next}
	if client != nil {
		handler.logger = client.logger
	}
	return handler
}

type logHandler struct {
	next   slog.Handler
	logger otellog.Logger
	attrs  []attribute.KeyValue
	prefix string
	// truncated records that attributes added with WithAttrs were shortened.
	truncated bool
}

func (handler *logHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return handler.next == nil || handler.next.Enabled(ctx, level)
}

func (handler *logHandler) Handle(ctx context.Context, record slog.Record) error {
	if handler.logger != nil {
		handler.export(ctx, record)
	}
	if handler.next != nil {
		return handler.next.Handle(ctx, record)
	}
	return nil
}

func (handler *logHandler) export(ctx context.Context, record slog.Record) {
	collected := attributeSet{values: append([]attribute.KeyValue{}, handler.attrs...), truncated: handler.truncated}
	record.Attrs(func(attr slog.Attr) bool {
		collected.add(handler.prefix, attr)
		return true
	})
	message, shortened := truncate(clean(record.Message), maxMessageBytes)
	collected.truncated = collected.truncated || shortened
	if strings.TrimSpace(message) == "" {
		message = emptyMessage
	}
	timestamp := record.Time
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	var exported otellog.Record
	exported.SetTimestamp(timestamp)
	// slog levels are offset from OTLP severity numbers by the value of Info.
	exported.SetSeverity(otellog.Severity(min(max(int(record.Level)+int(otellog.SeverityInfo), 1), 24)))
	exported.SetSeverityText(record.Level.String())
	exported.SetBody(attribute.StringValue(message))
	exported.AddAttributes(collected.limited()...)
	handler.logger.Emit(ctx, exported)
}

func (handler *logHandler) WithAttrs(attributes []slog.Attr) slog.Handler {
	derived := *handler
	collected := attributeSet{values: append([]attribute.KeyValue{}, handler.attrs...), truncated: handler.truncated}
	for _, attr := range attributes {
		collected.add(handler.prefix, attr)
	}
	derived.attrs, derived.truncated = collected.values, collected.truncated
	if handler.next != nil {
		derived.next = handler.next.WithAttrs(attributes)
	}
	return &derived
}

func (handler *logHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return handler
	}
	derived := *handler
	derived.prefix = handler.prefix + name + "."
	if handler.next != nil {
		derived.next = handler.next.WithGroup(name)
	}
	return &derived
}

// attributeSet flattens slog attributes into the scalar values ingestion accepts.
type attributeSet struct {
	values    []attribute.KeyValue
	truncated bool
}

func (set *attributeSet) add(prefix string, attr slog.Attr) {
	value := attr.Value.Resolve()
	if value.Kind() == slog.KindGroup {
		if attr.Key != "" {
			prefix += attr.Key + "."
		}
		for _, member := range value.Group() {
			set.add(prefix, member)
		}
		return
	}
	var converted attribute.Value
	switch value.Kind() {
	case slog.KindBool:
		converted = attribute.BoolValue(value.Bool())
	case slog.KindInt64:
		converted = attribute.Int64Value(value.Int64())
	case slog.KindUint64:
		if value.Uint64() > math.MaxInt64 {
			converted = attribute.StringValue(value.String())
		} else {
			converted = attribute.Int64Value(int64(value.Uint64()))
		}
	case slog.KindFloat64:
		converted = attribute.Float64Value(value.Float64())
	default:
		var text string
		switch {
		case value.Kind() == slog.KindTime:
			text = value.Time().Format(time.RFC3339Nano)
		case value.Kind() == slog.KindAny && value.Any() == nil:
			return
		case value.Kind() == slog.KindAny:
			if bytes, ok := value.Any().([]byte); ok {
				text = string(bytes)
			} else {
				text = fmt.Sprint(value.Any())
			}
		default:
			text = value.String()
		}
		text, shortened := truncate(clean(text), maxValueBytes)
		set.truncated = set.truncated || shortened
		if strings.TrimSpace(text) == "" {
			return
		}
		converted = attribute.StringValue(text)
	}
	key, shortened := truncate(clean(prefix+attr.Key), maxKeyBytes)
	set.truncated = set.truncated || shortened
	if strings.TrimSpace(key) == "" {
		key = "attribute"
	}
	set.put(key, converted)
}

// put keeps the last value of a repeated key, as ingestion does.
func (set *attributeSet) put(key string, value attribute.Value) {
	for index := range set.values {
		if string(set.values[index].Key) == key {
			// The slice may be shared with the handler that derived this set.
			set.values = append([]attribute.KeyValue{}, set.values...)
			set.values[index].Value = value
			return
		}
	}
	set.values = append(set.values, attribute.KeyValue{Key: attribute.Key(key), Value: value})
}

// limited applies the attribute count limit and marks removed content.
func (set *attributeSet) limited() []attribute.KeyValue {
	if len(set.values) <= maxAttributes && !set.truncated {
		return set.values
	}
	kept := set.values[:min(len(set.values), maxAttributes-1)]
	return append(append([]attribute.KeyValue{}, kept...), attribute.Bool(truncatedKey, true))
}

// clean replaces what DataSnoop cannot store.
func clean(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "\uFFFD")
}

// truncate shortens valid UTF-8 text to a byte limit without splitting a character.
func truncate(text string, limit int) (string, bool) {
	if len(text) <= limit {
		return text, false
	}
	for limit > 0 && text[limit]&0xC0 == 0x80 {
		limit--
	}
	return text[:limit], true
}
