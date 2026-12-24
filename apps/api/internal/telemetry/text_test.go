package telemetry

import (
	"errors"
	"testing"
	"time"
)

func TestValidationRejectsUnstorableTextInEveryField(t *testing.T) {
	const text = "before\x00after"
	operation := func(change func(*Operation)) error {
		value := Operation{Resource: validResource(), Correlation: validCorrelation(), Route: "/orders", Method: "GET", StatusCode: 500, StartedAt: time.Now(), Duration: time.Millisecond}
		change(&value)
		return value.Validate()
	}
	logRecord := func(change func(*Log)) error {
		value := Log{Resource: validResource(), Timestamp: time.Now(), Message: "failed"}
		change(&value)
		return value.Validate()
	}
	metric := func(change func(*Metric)) error {
		value := Metric{Resource: validResource(), Host: Host{ID: "host-01"}, SourceRole: SourceRoleMonitoredService, Timestamp: time.Now(), Name: "system.cpu.utilization", Unit: "1"}
		change(&value)
		return value.Validate()
	}
	if err := errors.Join(operation(func(*Operation) {}), logRecord(func(*Log) {}), metric(func(*Metric) {})); err != nil {
		t.Fatalf("records without NUL are valid: %v", err)
	}
	for name, err := range map[string]error{
		"service":           operation(func(value *Operation) { value.Resource.ServiceName = text }),
		"environment":       operation(func(value *Operation) { value.Resource.Environment = text }),
		"route":             operation(func(value *Operation) { value.Route = text }),
		"method":            operation(func(value *Operation) { value.Method = text }),
		"host ID":           operation(func(value *Operation) { value.Host.ID = text }),
		"host name only":    operation(func(value *Operation) { value.Host.Name = text }),
		"host name with ID": operation(func(value *Operation) { value.Host = Host{ID: "host-01", Name: text} }),
		"attribute key":     operation(func(value *Operation) { value.Attributes = []Attribute{{Key: text, Value: "value"}} }),
		"attribute value":   operation(func(value *Operation) { value.Attributes = []Attribute{{Key: "key", Value: text}} }),
		"log message":       logRecord(func(value *Log) { value.Message = text }),
		"log severity":      logRecord(func(value *Log) { value.Severity = text }),
		"log attribute":     logRecord(func(value *Log) { value.Attributes = []Attribute{{Key: "key", Value: text}} }),
		"metric name":       metric(func(value *Metric) { value.Name = text }),
		"metric attribute":  metric(func(value *Metric) { value.Attributes = []Attribute{{Key: "key", Value: text}} }),
	} {
		if !errors.Is(err, ErrUnstorableText) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}
