package postgres_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion"
	ingestpostgres "github.com/datasnoop/datasnoop/apps/api/internal/ingestion/postgres"
	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	"github.com/datasnoop/datasnoop/apps/api/internal/investigation/postgres"
	"github.com/datasnoop/datasnoop/apps/api/internal/telemetry"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	at        = time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	checkout  = telemetry.Resource{ServiceName: "checkout", Environment: "production"}
	selection = investigation.Selection{Service: "checkout", Environment: "production", From: at.Add(-time.Hour), To: at.Add(time.Hour)}
)

func seed(t *testing.T, batch ingestion.Batch) *postgres.Reader {
	t.Helper()
	url := os.Getenv("DATASNOOP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("DATASNOOP_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "TRUNCATE metrics, logs, operations, operation_identities, resources, hosts, services RESTART IDENTITY CASCADE"); err != nil {
		t.Fatal(err)
	}
	if outcome := ingestpostgres.New(pool).Persist(ctx, batch); outcome.Failed != nil || outcome.Rejected != 0 {
		t.Fatalf("seed outcome = %+v", outcome)
	}
	return postgres.New(pool)
}

func identifiers(index int) telemetry.Correlation {
	return telemetry.Correlation{TraceID: fmt.Sprintf("%032x", index), SpanID: fmt.Sprintf("%016x", index)}
}

func operation(index, status int, startedAt time.Time) telemetry.Operation {
	return telemetry.Operation{Resource: checkout, Correlation: identifiers(index), Route: "/orders", Method: "GET", StatusCode: status, StartedAt: startedAt, Duration: time.Millisecond}
}

func TestOccurrencePagesFilterStatusAndKeepStableOrder(t *testing.T) {
	otherRoute := operation(6, 500, at)
	otherRoute.Route = "/health"
	reader := seed(t, ingestion.Batch{Operations: []telemetry.Operation{
		operation(1, 500, at), operation(2, 503, at), operation(3, 500, at.Add(time.Minute)), operation(4, 404, at),
		operation(5, 500, at.Add(2*time.Hour)), otherRoute,
	}})
	ctx := context.Background()
	for _, test := range []struct {
		status int
		page   investigation.Page
		want   []int
	}{
		{0, investigation.Page{Limit: 10}, []int{3, 2, 1}},
		{0, investigation.Page{Limit: 2}, []int{3, 2}},
		{0, investigation.Page{Limit: 2, Offset: 2}, []int{1}},
		{0, investigation.Page{Limit: 2, Offset: 9}, nil},
		{500, investigation.Page{Limit: 10}, []int{3, 1}},
		{404, investigation.Page{Limit: 10}, []int{4}},
	} {
		items, err := reader.OccurrencePage(ctx, selection, "/orders", test.status, test.page)
		if err != nil {
			t.Fatal(err)
		}
		var got []int
		for _, item := range items {
			var index int
			if _, err := fmt.Sscanf(item.SpanID, "%x", &index); err != nil {
				t.Fatal(err)
			}
			got = append(got, index)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("status %d page %+v = %v, want %v", test.status, test.page, got, test.want)
		}
	}
	endpoints, err := reader.EndpointPage(ctx, selection, investigation.Page{Limit: 1, Offset: 1})
	if err != nil || len(endpoints) != 1 || endpoints[0].Route != "/health" {
		t.Errorf("second endpoint page = %+v, err = %v", endpoints, err)
	}
}

func TestOccurrenceReturnsAttributesHostAndSelectedLogs(t *testing.T) {
	failing := operation(1, 500, at)
	failing.Host = telemetry.Host{ID: "host-1", Name: "web-1"}
	failing.Attributes = []telemetry.Attribute{{Key: "order.id", Value: "42"}}
	logRecord := func(message, severity string, offset time.Duration, correlation telemetry.Correlation) telemetry.Log {
		return telemetry.Log{Resource: checkout, Correlation: correlation, Timestamp: at.Add(offset), Severity: severity, Message: message, Attributes: []telemetry.Attribute{{Key: "message", Value: message}}}
	}
	reader := seed(t, ingestion.Batch{
		Operations: []telemetry.Operation{failing, operation(2, 500, at)},
		Logs: []telemetry.Log{
			logRecord("second", "ERROR", time.Second, identifiers(1)),
			logRecord("first", "INFO", 0, identifiers(1)),
			logRecord("outside window", "ERROR", 2*time.Hour, identifiers(1)),
			logRecord("uncorrelated", "ERROR", 0, telemetry.Correlation{}),
			logRecord("other occurrence", "ERROR", 0, identifiers(3)),
		},
	})
	ctx := context.Background()
	item, err := reader.Occurrence(ctx, selection, identifiers(1).TraceID, identifiers(1).SpanID)
	if err != nil || item == nil {
		t.Fatalf("occurrence = %v, err = %v", item, err)
	}
	if item.Attributes["order.id"] != "42" || item.HostID != "host-1" || item.HostName != "web-1" || item.Method != "GET" {
		t.Errorf("occurrence = %+v", item)
	}
	for _, test := range []struct {
		severity string
		page     investigation.Page
		want     []string
	}{
		{"", investigation.Page{Limit: 10}, []string{"first", "second"}},
		{"", investigation.Page{Limit: 1, Offset: 1}, []string{"second"}},
		{"ERROR", investigation.Page{Limit: 10}, []string{"second"}},
	} {
		logs, err := reader.LogPage(ctx, selection, item.TraceID, item.SpanID, test.severity, test.page)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, entry := range logs {
			got = append(got, entry.Message)
			if entry.Attributes["message"] != entry.Message {
				t.Errorf("log attributes = %v", entry.Attributes)
			}
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("severity %q page %+v = %v, want %v", test.severity, test.page, got, test.want)
		}
	}
	if logs, err := reader.LogPage(ctx, selection, identifiers(2).TraceID, identifiers(2).SpanID, "", investigation.Page{Limit: 10}); err != nil || len(logs) != 0 {
		t.Errorf("logs of an occurrence without logs = %v, err = %v", logs, err)
	}

	otherEnvironment, earlier := selection, selection
	otherEnvironment.Environment = "staging"
	earlier.To = at
	for name, outside := range map[string]investigation.Selection{"environment": otherEnvironment, "window": earlier} {
		if item, err := reader.Occurrence(ctx, outside, identifiers(1).TraceID, identifiers(1).SpanID); err != nil || item != nil {
			t.Errorf("other %s: occurrence = %+v, err = %v", name, item, err)
		}
	}
}

func TestHostContextIdentifiesHosts(t *testing.T) {
	measure := func(service, host string, offset time.Duration, value float64) telemetry.Metric {
		return telemetry.Metric{Resource: telemetry.Resource{ServiceName: service, Environment: "production"}, Host: telemetry.Host{ID: host, Name: host + "-name"}, SourceRole: telemetry.SourceRoleMonitoredService, Timestamp: at.Add(offset), Name: "system.cpu.utilization", Unit: "1", Value: value}
	}
	platform := measure("checkout", "host-a", 0, .99)
	platform.SourceRole = telemetry.SourceRoleDataSnoopPlatform
	reader := seed(t, ingestion.Batch{Metrics: []telemetry.Metric{
		measure("checkout", "host-b", 0, .3), measure("checkout", "host-a", time.Minute, .2), measure("checkout", "host-a", -time.Minute, .1),
		measure("checkout", "host-old", -time.Hour, .4), measure("billing", "host-c", 0, .5), platform,
	}})
	for name, test := range map[string]struct {
		service, host string
		page          investigation.Page
		state         string
		values        []float64
	}{
		"known host":      {"checkout", "host-a", investigation.Page{Limit: 10}, "available", []float64{.1, .2}},
		"other host":      {"checkout", "host-b", investigation.Page{Limit: 10}, "available", []float64{.3}},
		"unknown host":    {"checkout", "", investigation.Page{Limit: 10}, "available", []float64{.1, .2, .3}},
		"second page":     {"checkout", "", investigation.Page{Limit: 2, Offset: 2}, "available", []float64{.3}},
		"stale host":      {"checkout", "host-old", investigation.Page{Limit: 10}, "stale", nil},
		"silent host":     {"checkout", "host-new", investigation.Page{Limit: 10}, "missing", nil},
		"missing service": {"shipping", "", investigation.Page{Limit: 10}, "missing", nil},
	} {
		t.Run(name, func(t *testing.T) {
			state, items, err := reader.HostContextPage(context.Background(), test.service, "production", test.host, at, 5*time.Minute, test.page)
			if err != nil {
				t.Fatal(err)
			}
			var values []float64
			for _, item := range items {
				values = append(values, item.Value)
				if item.HostID == "" || item.HostName != item.HostID+"-name" || (test.host != "" && item.HostID != test.host) {
					t.Errorf("measurement host = %q (%q)", item.HostID, item.HostName)
				}
			}
			if state != test.state || !slices.Equal(values, test.values) {
				t.Errorf("state = %s, values = %v; want %s, %v", state, values, test.state, test.values)
			}
		})
	}
}
