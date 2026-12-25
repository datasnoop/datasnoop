//go:build e2e

package e2e

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	commonv1 "go.opentelemetry.io/proto/otlp/common/v1"
	resourcev1 "go.opentelemetry.io/proto/otlp/resource/v1"
)

// The demonstration is an application that uses only the Go SDK, so this covers
// everything such an application sends by itself.
func TestGoApplicationSendsItsTelemetry(t *testing.T) {
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	at := time.Now().UTC()

	application := exec.Command(requireEnvironment(t, "DATASNOOP_E2E_DEMO"))
	application.Env = []string{
		"DATASNOOP_ENDPOINT=http://" + server.settings["DATASNOOP_GRPC_ADDRESS"],
		"DATASNOOP_INGESTION_TOKEN=" + ingestionToken,
	}
	if output, err := application.CombinedOutput(); err != nil {
		t.Fatalf("run demonstration: %v\n%s", err, output)
	}

	// Another host of the same service reports at the same time.
	server.sendCPUFrom(&resourcev1.Resource{Attributes: []*commonv1.KeyValue{
		attribute("service.name", "checkout"), attribute("datasnoop.source.role", "monitored-service"), attribute("host.id", "another-host"),
	}}, at, 0.5)

	selection := around(at, map[string]any{"route": "/orders/:orderID"})
	var occurrences occurrencesResult
	server.query(&occurrences, `query($from: String!, $to: String!, $route: String!) {
		occurrences(service: "checkout", environment: "default", from: $from, to: $to, route: $route) {
			items { traceId spanId status }
		}
	}`, selection)
	if len(occurrences.Occurrences.Items) != 2 {
		t.Fatalf("failing requests = %+v, want 2", occurrences.Occurrences.Items)
	}

	variables := around(at, map[string]any{"traceId": occurrences.Occurrences.Items[0].TraceID, "spanId": occurrences.Occurrences.Items[0].SpanID})
	var result occurrenceResult
	server.query(&result, strings.Replace(occurrenceQuery, `environment: "production"`, `environment: "default"`, 1), variables)
	occurrence := result.Occurrence
	if occurrence == nil || len(occurrence.Logs.Items) != 1 {
		t.Fatalf("occurrence = %+v, want one correlated log", occurrence)
	}
	log := occurrence.Logs.Items[0]
	if log.Message != "payment provider failed" || log.Severity != "ERROR" || !contains(log.Attributes, attributeResult{"payment.attempt", "1"}) || !contains(log.Attributes, attributeResult{"datasnoop.truncated", "true"}) {
		t.Fatalf("correlated log = %+v", log)
	}

	hostname, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	context := occurrence.HostContext
	if occurrence.Host == nil || occurrence.Host.Name != hostname || context.State != "available" || len(context.Hosts) != 1 || context.Hosts[0].Name != hostname {
		t.Fatalf("host = %+v, context = %+v", occurrence.Host, context)
	}
	measured := []string{}
	for _, measurement := range context.Hosts[0].Measurements {
		measured = append(measured, measurement.Name)
	}
	for _, name := range []string{"system.cpu.utilization", "system.memory.utilization", "system.memory.usage", "system.filesystem.utilization"} {
		if !slices.Contains(measured, name) {
			t.Errorf("measurements = %v, want %s", measured, name)
		}
	}

	if diagnostics := server.diagnostics().PlatformDiagnostics; diagnostics.Rejected != 0 {
		t.Fatalf("rejected records = %d", diagnostics.Rejected)
	}
}
