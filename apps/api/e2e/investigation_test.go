//go:build e2e

package e2e

import (
	"encoding/hex"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	collectortracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const endpointsQuery = `query($from: String!, $to: String!, $first: Int, $after: String) {
	endpoints(service: "checkout", environment: "production", from: $from, to: $to, first: $first, after: $after) {
		items { route requests errors averageDurationMs } nextCursor
	}
}`

const occurrencesQuery = `query($from: String!, $to: String!, $route: String!, $status: Int, $first: Int, $after: String) {
	occurrences(service: "checkout", environment: "production", from: $from, to: $to, route: $route, status: $status, first: $first, after: $after) {
		items { traceId spanId status } nextCursor
	}
}`

const occurrenceQuery = `query($from: String!, $to: String!, $traceId: String!, $spanId: String!, $severity: String) {
	occurrence(service: "checkout", environment: "production", from: $from, to: $to, traceId: $traceId, spanId: $spanId) {
		route method status startedAt durationMs
		attributes { key value }
		host { id name }
		logs(severity: $severity) { items { message severity timestamp attributes { key value } } nextCursor }
		hostContext { state hosts { id name measurements { name unit value timestamp } } nextCursor }
	}
}`

type endpointsResult struct {
	Endpoints struct {
		Items []struct {
			Route             string
			Requests, Errors  int
			AverageDurationMs float64
		}
		NextCursor *string
	}
}

type occurrencesResult struct {
	Occurrences struct {
		Items []struct {
			TraceID, SpanID string
			Status          int
		}
		NextCursor *string
	}
}

type attributeResult struct{ Key, Value string }

type occurrenceResult struct {
	Occurrence *struct {
		Route, Method string
		Status        int
		StartedAt     time.Time
		DurationMs    float64
		Attributes    []attributeResult
		Host          *struct{ ID, Name string }
		Logs          struct {
			Items []struct {
				Message, Severity string
				Timestamp         time.Time
				Attributes        []attributeResult
			}
		}
		HostContext struct {
			State string
			Hosts []struct {
				ID, Name     string
				Measurements []struct {
					Name, Unit string
					Value      float64
					Timestamp  time.Time
				}
			}
		}
	}
}

// around selects one hour before and after a time.
func around(at time.Time, extra map[string]any) map[string]any {
	variables := map[string]any{"from": at.Add(-time.Hour).Format(time.RFC3339), "to": at.Add(time.Hour).Format(time.RFC3339)}
	for name, value := range extra {
		variables[name] = value
	}
	return variables
}

func (server *server) open(index int, at time.Time, extra map[string]any) occurrenceResult {
	server.t.Helper()
	variables := around(at, extra)
	variables["traceId"], variables["spanId"] = hex.EncodeToString(traceID(index)), hex.EncodeToString(spanID(index))
	var result occurrenceResult
	server.query(&result, occurrenceQuery, variables)
	if result.Occurrence == nil {
		server.t.Fatalf("occurrence %d was not found", index)
	}
	return result
}

func messages(result occurrenceResult) []string {
	found := []string{}
	for _, item := range result.Occurrence.Logs.Items {
		found = append(found, item.Message)
	}
	return found
}

func TestInvestigationJourney(t *testing.T) {
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	at := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)

	server.sendSpans("host-1",
		span(1, "/orders/:orderID", 500, at, 5*time.Second, attribute("order.id", "42")),
		span(2, "/orders/:orderID", 503, at.Add(time.Minute), 3*time.Second),
		span(3, "/orders/:orderID", 200, at, 4*time.Second),
		span(4, "/health", 200, at, time.Millisecond),
	)
	server.sendSpans("", span(5, "/anonymous", 500, at, time.Second))
	server.sendSpans("host-old", span(6, "/anonymous", 500, at, time.Second))
	server.sendSpans("host-silent", span(7, "/anonymous", 500, at, time.Second))
	if rejected, err := server.sendLogs(
		logRecord(1, "payment failed", "ERROR", at.Add(2*time.Second), attribute("provider", "example")),
		logRecord(1, "payment started", "INFO", at.Add(time.Second)),
		logRecord(0, "unrelated", "ERROR", at.Add(time.Second)),
	); err != nil || rejected != 0 {
		t.Fatalf("rejected = %d, err = %v", rejected, err)
	}
	server.sendCPU("host-1", at, .9)
	server.sendCPU("host-2", at, .1)
	server.sendCPU("host-old", at.Add(-time.Hour), .5)

	var endpoints endpointsResult
	server.query(&endpoints, endpointsQuery, around(at, map[string]any{"first": 1}))
	if endpoints.Endpoints.NextCursor == nil || len(endpoints.Endpoints.Items) != 1 {
		t.Fatalf("first endpoint page = %+v", endpoints)
	}
	server.query(&endpoints, endpointsQuery, around(at, nil))
	if endpoints.Endpoints.NextCursor != nil || len(endpoints.Endpoints.Items) != 3 {
		t.Fatalf("endpoints = %+v", endpoints)
	}
	for _, item := range endpoints.Endpoints.Items {
		if item.Route == "/orders/:orderID" && (item.Requests != 3 || item.Errors != 2 || item.AverageDurationMs != 4000) {
			t.Errorf("failing endpoint = %+v", item)
		}
	}

	route := map[string]any{"route": "/orders/:orderID", "first": 1}
	var page occurrencesResult
	server.query(&page, occurrencesQuery, around(at, route))
	if len(page.Occurrences.Items) != 1 || page.Occurrences.Items[0].Status != 503 || page.Occurrences.NextCursor == nil {
		t.Fatalf("newest occurrence = %+v", page)
	}
	route["after"] = *page.Occurrences.NextCursor
	page = occurrencesResult{}
	server.query(&page, occurrencesQuery, around(at, route))
	if len(page.Occurrences.Items) != 1 || page.Occurrences.Items[0].SpanID != hex.EncodeToString(spanID(1)) || page.Occurrences.NextCursor != nil {
		t.Fatalf("second occurrence page = %+v", page)
	}
	page = occurrencesResult{}
	server.query(&page, occurrencesQuery, around(at, map[string]any{"route": "/orders/:orderID", "status": 503}))
	if len(page.Occurrences.Items) != 1 || page.Occurrences.Items[0].Status != 503 {
		t.Fatalf("occurrences filtered by status = %+v", page)
	}

	opened := server.open(1, at, nil)
	item := opened.Occurrence
	if item.Route != "/orders/:orderID" || item.Method != "GET" || item.Status != 500 || !item.StartedAt.Equal(at) || item.DurationMs != 5000 {
		t.Errorf("request details = %+v", item)
	}
	if !contains(item.Attributes, attributeResult{"order.id", "42"}) {
		t.Errorf("occurrence attributes = %v", item.Attributes)
	}
	if got := messages(opened); !reflect.DeepEqual(got, []string{"payment started", "payment failed"}) {
		t.Fatalf("correlated logs = %v", got)
	}
	if got := item.Logs.Items[1].Attributes; !contains(got, attributeResult{"provider", "example"}) {
		t.Errorf("log attributes = %v", got)
	}
	if got := messages(server.open(1, at, map[string]any{"severity": "ERROR"})); !reflect.DeepEqual(got, []string{"payment failed"}) {
		t.Errorf("logs filtered by severity = %v", got)
	}
	if got := messages(server.open(2, at, nil)); len(got) != 0 {
		t.Errorf("logs of an occurrence without logs = %v", got)
	}

	if item.Host == nil || item.Host.ID != "host-1" || item.Host.Name != "host-1-name" {
		t.Errorf("host = %+v", item.Host)
	}
	if hosts := item.HostContext.Hosts; item.HostContext.State != "available" || len(hosts) != 1 || hosts[0].ID != "host-1" || len(hosts[0].Measurements) != 1 || hosts[0].Measurements[0].Value != .9 {
		t.Errorf("context of a known host = %+v", item.HostContext)
	}
	if context := server.open(5, at, nil).Occurrence.HostContext; context.State != "available" || len(context.Hosts) != 2 || context.Hosts[0].ID != "host-1" || context.Hosts[1].ID != "host-2" {
		t.Errorf("context without a host = %+v", context)
	}
	if context := server.open(6, at, nil).Occurrence.HostContext; context.State != "stale" || len(context.Hosts) != 0 {
		t.Errorf("context of a stale host = %+v", context)
	}
	if context := server.open(7, at, nil).Occurrence.HostContext; context.State != "missing" || len(context.Hosts) != 0 {
		t.Errorf("context of a silent host = %+v", context)
	}
}

func contains(attributes []attributeResult, wanted attributeResult) bool {
	for _, item := range attributes {
		if item == wanted {
			return true
		}
	}
	return false
}

func TestInvalidQueriesDoNotStopTheServer(t *testing.T) {
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	at := time.Now()
	for name, variables := range map[string]map[string]any{
		"negative cursor":  around(at, map[string]any{"after": "-1"}),
		"malformed cursor": around(at, map[string]any{"after": "next"}),
		"empty window":     around(at, map[string]any{"to": at.Add(-time.Hour).Format(time.RFC3339)}),
	} {
		if data, failures := server.queryErrors(endpointsQuery, variables); failures == "" {
			t.Errorf("%s was accepted: %s", name, data)
		}
	}
	server.query(&endpointsResult{}, endpointsQuery, around(at, nil))
}

func TestCredentialsAreSeparate(t *testing.T) {
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	at := time.Now().UTC()
	server.sendSpans("", span(1, "/secret-route", 500, at, time.Second))
	body := graphqlBody(t, endpointsQuery, around(at, nil))

	for name, authorization := range map[string]string{"no token": "", "wrong token": "Bearer wrong", "ingestion token": "Bearer " + ingestionToken} {
		if code, content := server.request(http.MethodPost, "/graphql", authorization, body); code != http.StatusUnauthorized || strings.Contains(content, "secret-route") {
			t.Errorf("%s: query status = %d, body = %s", name, code, content)
		}
		if code, content := server.request(http.MethodGet, "/retention", authorization, ""); code != http.StatusUnauthorized || strings.Contains(content, "720h") {
			t.Errorf("%s: retention status = %d, body = %s", name, code, content)
		}
	}
	if code, content := server.request(http.MethodPost, "/graphql", "Bearer "+queryToken, body); code != http.StatusOK || !strings.Contains(content, "secret-route") {
		t.Errorf("query token: status = %d, body = %s", code, content)
	}
	for _, path := range []string{"/health/live", "/health/ready"} {
		if code, content := server.request(http.MethodGet, path, "", ""); code != http.StatusOK || content != "" {
			t.Errorf("%s: status = %d, body = %q", path, code, content)
		}
	}

	request := &collectortracev1.ExportTraceServiceRequest{ResourceSpans: []*tracev1.ResourceSpans{{Resource: resource(""), ScopeSpans: []*tracev1.ScopeSpans{{Spans: []*tracev1.Span{span(2, "/secret-route", 500, at, time.Second)}}}}}}
	if _, err := collectortracev1.NewTraceServiceClient(server.telemetry).Export(withToken(queryToken), request); status.Code(err) != codes.Unauthenticated {
		t.Errorf("ingestion with the query token: %v", err)
	}
}
