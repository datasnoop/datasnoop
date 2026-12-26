package postgres

import (
	"context"
	"maps"
	"os"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion"
	"github.com/datasnoop/datasnoop/apps/api/internal/telemetry"
	"github.com/jackc/pgx/v5/pgxpool"
)

func cleanPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATASNOOP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("DATASNOOP_TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(context.Background(), "TRUNCATE metrics, logs, operations, operation_identities, resources, hosts, services RESTART IDENTITY CASCADE"); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPersistStoresAttributesOfEverySignalInMixedBatch(t *testing.T) {
	pool := cleanPool(t)
	ctx := context.Background()
	resource := telemetry.Resource{ServiceName: "checkout"}
	host := telemetry.Host{ID: "host-1"}
	at := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	attributes := func(signal string) []telemetry.Attribute {
		return []telemetry.Attribute{{Key: "signal", Value: signal}, {Key: "quote", Value: `"é" \ {}`}}
	}
	valid := telemetry.Log{Resource: resource, Timestamp: at, Message: "failed", Attributes: attributes("logs")}
	unstorable := valid
	unstorable.Message = "failed\x00"
	unstorableSeverity := valid
	unstorableSeverity.Severity = "ERROR\x00"
	withoutAttributes := valid
	withoutAttributes.Attributes = nil
	outcome := New(pool).Persist(ctx, ingestion.Batch{
		Operations: []telemetry.Operation{{Resource: resource, Correlation: telemetry.Correlation{TraceID: "00112233445566778899aabbccddeeff", SpanID: "0011223344556677"}, Route: "/orders", Method: "GET", StatusCode: 500, StartedAt: at, Duration: time.Millisecond, Attributes: attributes("operations")}},
		Logs:       []telemetry.Log{valid, unstorable, unstorableSeverity, withoutAttributes},
		Metrics:    []telemetry.Metric{{Resource: resource, Host: host, SourceRole: telemetry.SourceRoleMonitoredService, Timestamp: at, Name: "system.cpu.utilization", Unit: "1", Value: .5, Attributes: attributes("metrics")}},
	})
	if outcome.Failed != nil || outcome.Committed != 4 || outcome.Rejected != 2 {
		t.Fatalf("outcome = %+v", outcome)
	}
	for _, signal := range []string{"operations", "logs", "metrics"} {
		var stored map[string]string
		if err := pool.QueryRow(ctx, "SELECT attributes FROM "+signal+" ORDER BY id LIMIT 1").Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if want := map[string]string{"signal": signal, "quote": `"é" \ {}`}; !maps.Equal(stored, want) {
			t.Errorf("%s attributes = %v, want %v", signal, stored, want)
		}
	}
	var empty int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM logs WHERE attributes = '{}'::jsonb").Scan(&empty); err != nil || empty != 1 {
		t.Errorf("logs with empty attributes = %d, err = %v; want 1", empty, err)
	}
}

func TestPersistKeepsKnownHostName(t *testing.T) {
	pool := cleanPool(t)
	ctx := context.Background()
	store := New(pool)
	for _, step := range []struct {
		host telemetry.Host
		want string
	}{
		{telemetry.Host{ID: "host-1"}, ""},
		{telemetry.Host{ID: "host-1", Name: "web-1"}, "web-1"},
		{telemetry.Host{ID: "host-1"}, "web-1"},
		{telemetry.Host{ID: "host-1", Name: "web-2"}, "web-2"},
	} {
		outcome := store.Persist(ctx, ingestion.Batch{Logs: []telemetry.Log{{Resource: telemetry.Resource{ServiceName: "checkout"}, Host: step.host, Timestamp: time.Now(), Message: "started"}}})
		if outcome.Failed != nil {
			t.Fatal(outcome.Failed)
		}
		var name string
		if err := pool.QueryRow(ctx, "SELECT COALESCE(name, '') FROM hosts WHERE stable_id = 'host-1'").Scan(&name); err != nil || name != step.want {
			t.Fatalf("after %+v the name is %q, err = %v; want %q", step.host, name, err, step.want)
		}
	}
}
