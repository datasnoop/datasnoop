// Package postgres adapts DataSnoop investigation queries to PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Reader struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Reader { return &Reader{pool: pool} }

// Endpoints returns every endpoint summary of a service.
func (reader *Reader) Endpoints(ctx context.Context, service, environment string, from, to time.Time) ([]investigation.EndpointSummary, error) {
	return reader.EndpointPage(ctx, investigation.Selection{Service: service, Environment: environment, From: from, To: to}, investigation.Page{})
}

// EndpointPage orders endpoints by server errors, most affected first.
func (reader *Reader) EndpointPage(ctx context.Context, selection investigation.Selection, page investigation.Page) ([]investigation.EndpointSummary, error) {
	rows, err := reader.pool.Query(ctx, `SELECT operations.route, count(*), count(*) FILTER (WHERE operations.status_code >= 500), avg(operations.duration_ns)::bigint
		FROM operations JOIN services ON services.id = operations.service_id
		WHERE services.name=$1 AND services.environment=$2 AND operations.started_at >= $3 AND operations.started_at < $4
		GROUP BY operations.route
		ORDER BY count(*) FILTER (WHERE operations.status_code >= 500) DESC, operations.route
		LIMIT NULLIF($5::bigint, 0) OFFSET $6`,
		selection.Service, selection.Environment, selection.From, selection.To, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (investigation.EndpointSummary, error) {
		var item investigation.EndpointSummary
		err := row.Scan(&item.Route, &item.Requests, &item.Errors, &item.AverageDuration)
		return item, err
	})
}

// Occurrences returns every operation of a route with the given status.
func (reader *Reader) Occurrences(ctx context.Context, service, environment, route string, status int, from, to time.Time) ([]investigation.Occurrence, error) {
	return reader.OccurrencePage(ctx, investigation.Selection{Service: service, Environment: environment, From: from, To: to}, route, status, investigation.Page{})
}

// OccurrencePage returns operations of a route, newest first, without their
// attributes or host. A zero status selects every server error.
func (reader *Reader) OccurrencePage(ctx context.Context, selection investigation.Selection, route string, status int, page investigation.Page) ([]investigation.Occurrence, error) {
	rows, err := reader.pool.Query(ctx, `SELECT operations.trace_id, operations.span_id, COALESCE(operations.parent_span_id, ''), operations.route, operations.method, operations.status_code, operations.started_at, operations.duration_ns
		FROM operations JOIN services ON services.id=operations.service_id
		WHERE services.name=$1 AND services.environment=$2 AND operations.started_at >= $3 AND operations.started_at < $4
		AND operations.route=$5 AND (operations.status_code=$6::int OR ($6::int=0 AND operations.status_code >= 500))
		ORDER BY operations.started_at DESC, operations.id DESC
		LIMIT NULLIF($7::bigint, 0) OFFSET $8`,
		selection.Service, selection.Environment, selection.From, selection.To, route, status, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (investigation.Occurrence, error) {
		var item investigation.Occurrence
		err := row.Scan(&item.TraceID, &item.SpanID, &item.ParentSpanID, &item.Route, &item.Method, &item.StatusCode, &item.StartedAt, &item.Duration)
		return item, err
	})
}

// Occurrence returns one operation with its attributes and host, or nil when
// the selection does not contain it.
func (reader *Reader) Occurrence(ctx context.Context, selection investigation.Selection, traceID, spanID string) (*investigation.Occurrence, error) {
	var item investigation.Occurrence
	err := reader.pool.QueryRow(ctx, `SELECT operations.trace_id, operations.span_id, COALESCE(operations.parent_span_id, ''), operations.route, operations.method, operations.status_code, operations.started_at, operations.duration_ns, operations.attributes, COALESCE(hosts.stable_id, ''), COALESCE(hosts.name, '')
		FROM operations JOIN services ON services.id=operations.service_id
		JOIN resources ON resources.id=operations.resource_id LEFT JOIN hosts ON hosts.id=resources.host_id
		WHERE services.name=$1 AND services.environment=$2 AND operations.started_at >= $3 AND operations.started_at < $4
		AND operations.trace_id=$5 AND operations.span_id=$6`,
		selection.Service, selection.Environment, selection.From, selection.To, traceID, spanID).
		Scan(&item.TraceID, &item.SpanID, &item.ParentSpanID, &item.Route, &item.Method, &item.StatusCode, &item.StartedAt, &item.Duration, &item.Attributes, &item.HostID, &item.HostName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// CorrelatedLogs returns every log of an operation, whatever its time.
func (reader *Reader) CorrelatedLogs(ctx context.Context, service, environment, traceID, spanID, severity string) ([]investigation.LogEntry, error) {
	always := investigation.Selection{Service: service, Environment: environment, From: time.Unix(0, 0), To: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)}
	return reader.LogPage(ctx, always, traceID, spanID, severity, investigation.Page{})
}

// LogPage returns the logs that carry an operation's identifiers in
// chronological order. An empty severity selects every log.
func (reader *Reader) LogPage(ctx context.Context, selection investigation.Selection, traceID, spanID, severity string, page investigation.Page) ([]investigation.LogEntry, error) {
	rows, err := reader.pool.Query(ctx, `SELECT logs.timestamp, COALESCE(logs.severity,''), logs.message, logs.trace_id, logs.span_id, logs.attributes
		FROM logs JOIN services ON services.id=logs.service_id
		WHERE services.name=$1 AND services.environment=$2 AND logs.timestamp >= $3 AND logs.timestamp < $4
		AND logs.trace_id=$5 AND logs.span_id=$6 AND ($7='' OR logs.severity=$7)
		ORDER BY logs.timestamp ASC, logs.id ASC
		LIMIT NULLIF($8::bigint, 0) OFFSET $9`,
		selection.Service, selection.Environment, selection.From, selection.To, traceID, spanID, severity, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (investigation.LogEntry, error) {
		var item investigation.LogEntry
		err := row.Scan(&item.Timestamp, &item.Severity, &item.Message, &item.TraceID, &item.SpanID, &item.Attributes)
		return item, err
	})
}

// HostMeasurements returns every measurement of a service's hosts around a
// time, or a single entry that carries only the stale or missing state.
func (reader *Reader) HostMeasurements(ctx context.Context, service, environment string, at time.Time, window time.Duration) ([]investigation.HostContext, error) {
	state, items, err := reader.HostContextPage(ctx, service, environment, "", at, window, investigation.Page{})
	if err != nil {
		return nil, err
	}
	if state != investigation.HostContextAvailable {
		return []investigation.HostContext{{State: state}}, nil
	}
	return items, nil
}

const hostMeasurements = ` FROM metrics JOIN services ON services.id=metrics.service_id
	JOIN resources ON resources.id=metrics.resource_id JOIN hosts ON hosts.id=resources.host_id
	WHERE services.name=$1 AND services.environment=$2 AND metrics.source_role='monitored-service'
	AND ($3='' OR hosts.stable_id=$3)`

// HostContextPage returns the measurements around a time, ordered by host and
// then by time, and whether any exist. An empty hostID selects every host that
// reported for the service.
func (reader *Reader) HostContextPage(ctx context.Context, service, environment, hostID string, at time.Time, window time.Duration, page investigation.Page) (string, []investigation.HostContext, error) {
	from, to := at.Add(-window), at.Add(window)
	var state string
	if err := reader.pool.QueryRow(ctx, `SELECT CASE
		WHEN EXISTS (SELECT 1`+hostMeasurements+` AND metrics.timestamp >= $4 AND metrics.timestamp <= $5) THEN 'available'
		WHEN EXISTS (SELECT 1`+hostMeasurements+` AND metrics.timestamp < $4) THEN 'stale'
		ELSE 'missing' END`, service, environment, hostID, from, to).Scan(&state); err != nil {
		return "", nil, err
	}
	if state != investigation.HostContextAvailable {
		return state, nil, nil
	}
	rows, err := reader.pool.Query(ctx, `SELECT hosts.stable_id, COALESCE(hosts.name, ''), metrics.name, metrics.unit, metrics.value, metrics.timestamp, metrics.attributes`+hostMeasurements+`
		AND metrics.timestamp >= $4 AND metrics.timestamp <= $5
		ORDER BY hosts.stable_id, metrics.timestamp, metrics.id
		LIMIT NULLIF($6::bigint, 0) OFFSET $7`, service, environment, hostID, from, to, page.Limit, page.Offset)
	if err != nil {
		return "", nil, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (investigation.HostContext, error) {
		item := investigation.HostContext{State: state}
		err := row.Scan(&item.HostID, &item.HostName, &item.Name, &item.Unit, &item.Value, &item.Timestamp, &item.Attributes)
		return item, err
	})
	return state, items, err
}
