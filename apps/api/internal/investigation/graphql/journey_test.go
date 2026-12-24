package graphql_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	"github.com/datasnoop/datasnoop/apps/api/internal/investigation/graphql"
)

var startedAt = time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)

// journey returns count items for every list, honoring the requested page.
type journey struct {
	reader
	count   int
	failure error
}

func pageOf[Item any](count int, page investigation.Page, item func(int) Item) []Item {
	items := []Item{}
	for index := page.Offset; index < count && len(items) < page.Limit; index++ {
		items = append(items, item(index))
	}
	return items
}

func (source journey) EndpointPage(_ context.Context, _ investigation.Selection, page investigation.Page) ([]investigation.EndpointSummary, error) {
	return pageOf(source.count, page, func(index int) investigation.EndpointSummary {
		return investigation.EndpointSummary{Route: fmt.Sprintf("/route-%d", index), Requests: 2, Errors: 1, AverageDuration: time.Hour + 500*time.Microsecond}
	}), source.failure
}

func (source journey) OccurrencePage(_ context.Context, _ investigation.Selection, route string, status int, page investigation.Page) ([]investigation.Occurrence, error) {
	return pageOf(source.count, page, func(index int) investigation.Occurrence {
		return investigation.Occurrence{SpanID: fmt.Sprint(index), Route: route, StatusCode: max(status, 500), StartedAt: startedAt, Duration: time.Hour}
	}), source.failure
}

func (source journey) Occurrence(_ context.Context, _ investigation.Selection, traceID, spanID string) (*investigation.Occurrence, error) {
	if traceID == "unknown" {
		return nil, source.failure
	}
	return &investigation.Occurrence{TraceID: traceID, SpanID: spanID, StartedAt: startedAt, Attributes: map[string]string{"b": "2", "a": "1"}}, source.failure
}

func (source journey) LogPage(_ context.Context, _ investigation.Selection, _, _, severity string, page investigation.Page) ([]investigation.LogEntry, error) {
	return pageOf(source.count, page, func(index int) investigation.LogEntry {
		return investigation.LogEntry{Severity: severity, Message: fmt.Sprint(index), Timestamp: startedAt}
	}), source.failure
}

func (source journey) HostContextPage(_ context.Context, _, _, _ string, at time.Time, _ time.Duration, page investigation.Page) (string, []investigation.HostContext, error) {
	return "available", pageOf(source.count, page, func(index int) investigation.HostContext {
		return investigation.HostContext{HostID: fmt.Sprintf("host-%d", index/2), Value: float64(index), Timestamp: at}
	}), source.failure
}

func (journey) Diagnostics(context.Context) graphql.Diagnostics {
	return graphql.Diagnostics{RestartID: "restart-1", Accepted: 3_000_000_000, Rejected: 1}
}

const window = `service: "checkout", environment: "production", from: "2026-08-22T12:00:00Z", to: "2026-08-22T13:00:00Z"`

func ask(t *testing.T, source journey, query string) (data, failures string) {
	t.Helper()
	handler, err := graphql.Handler(source)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(string(payload))))
	var body struct{ Data, Errors json.RawMessage }
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("body = %s: %v", response.Body, err)
	}
	return string(body.Data), string(body.Errors)
}

func requireAnswer(t *testing.T, source journey, query, want string) {
	t.Helper()
	if data, failures := ask(t, source, query); failures != "" || data != want {
		t.Errorf("query %s\n got %s %s\nwant %s", query, data, failures, want)
	}
}

func TestListsReturnBoundedPagesWithCursors(t *testing.T) {
	source := journey{count: 3}
	requireAnswer(t, source, `{ endpoints(`+window+`, first: 2) { items { route averageDurationMs } nextCursor } }`,
		`{"endpoints":{"items":[{"averageDurationMs":3600000.5,"route":"/route-0"},{"averageDurationMs":3600000.5,"route":"/route-1"}],"nextCursor":"2"}}`)
	requireAnswer(t, source, `{ endpoints(`+window+`, first: 2, after: "2") { items { route } nextCursor } }`,
		`{"endpoints":{"items":[{"route":"/route-2"}],"nextCursor":null}}`)
	requireAnswer(t, source, `{ occurrences(`+window+`, route: "/orders", status: 503, first: 1) { items { route status durationMs } nextCursor } }`,
		`{"occurrences":{"items":[{"durationMs":3600000,"route":"/orders","status":503}],"nextCursor":"1"}}`)
	requireAnswer(t, source, `{ occurrence(`+window+`, traceId: "t", spanId: "s") { logs(severity: "ERROR", first: 1, after: "1") { items { message severity } nextCursor } } }`,
		`{"occurrence":{"logs":{"items":[{"message":"1","severity":"ERROR"}],"nextCursor":"2"}}}`)
	requireAnswer(t, source, `{ occurrence(`+window+`, traceId: "t", spanId: "s") { hostContext(first: 3) { state hosts { id measurements { value } } nextCursor } } }`,
		`{"occurrence":{"hostContext":{"hosts":[{"id":"host-0","measurements":[{"value":0},{"value":1}]},{"id":"host-1","measurements":[{"value":2}]}],"nextCursor":null,"state":"available"}}}`)

	data, failures := ask(t, journey{count: 500}, `{ endpoints(`+window+`) { items { route } nextCursor } }`)
	if failures != "" || strings.Count(data, `"route"`) != 100 || !strings.Contains(data, `"nextCursor":"100"`) {
		t.Errorf("default page: %s %s", data, failures)
	}
}

func TestOccurrenceCarriesAttributesAndMissingValues(t *testing.T) {
	requireAnswer(t, journey{}, `{ occurrence(`+window+`, traceId: "t", spanId: "s") { traceId startedAt parentSpanId host { id } attributes { key value } logs { items { message } } } }`,
		`{"occurrence":{"attributes":[{"key":"a","value":"1"},{"key":"b","value":"2"}],"host":null,"logs":{"items":[]},"parentSpanId":null,"startedAt":"2026-08-22T12:00:00Z","traceId":"t"}}`)
	requireAnswer(t, journey{}, `{ occurrence(`+window+`, traceId: "unknown", spanId: "s") { traceId } }`, `{"occurrence":null}`)
}

func TestDiagnosticsReportLargeCounts(t *testing.T) {
	requireAnswer(t, journey{}, `{ platformDiagnostics { restartId accepted rejected } }`,
		`{"platformDiagnostics":{"accepted":3000000000,"rejected":1,"restartId":"restart-1"}}`)
}

func TestInvalidInputIsReported(t *testing.T) {
	for name, test := range map[string]struct{ query, message string }{
		"negative cursor":           {`{ endpoints(` + window + `, after: "-1") { nextCursor } }`, "after must be"},
		"malformed cursor":          {`{ endpoints(` + window + `, after: "1x") { nextCursor } }`, "after must be"},
		"empty cursor":              {`{ endpoints(` + window + `, after: "") { nextCursor } }`, "after must be"},
		"overflowing cursor":        {`{ endpoints(` + window + `, after: "99999999999999999999") { nextCursor } }`, "after must be"},
		"page of zero":              {`{ endpoints(` + window + `, first: 0) { nextCursor } }`, "first must be"},
		"page above limit":          {`{ endpoints(` + window + `, first: 101) { nextCursor } }`, "first must be"},
		"negative occurrences page": {`{ occurrences(` + window + `, route: "/", after: "-1") { nextCursor } }`, "after must be"},
		"negative logs page":        {`{ occurrence(` + window + `, traceId: "t", spanId: "s") { logs(after: "-1") { nextCursor } } }`, "after must be"},
		"negative host page":        {`{ occurrence(` + window + `, traceId: "t", spanId: "s") { hostContext(after: "-1") { state } } }`, "after must be"},
		"status out of range":       {`{ occurrences(` + window + `, route: "/", status: 0) { nextCursor } }`, "status must be"},
		"NUL in route":              {`{ occurrences(` + window + `, route: "\u0000") { nextCursor } }`, "route must not"},
		"window ends at start":      {`{ endpoints(service: "a", environment: "b", from: "2026-08-22T12:00:00Z", to: "2026-08-22T12:00:00Z") { nextCursor } }`, "to must be after from"},
		"window ends before start":  {`{ occurrences(service: "a", environment: "b", from: "2026-08-22T12:00:00Z", to: "2026-08-22T11:00:00Z", route: "/") { nextCursor } }`, "to must be after from"},
		"malformed time":            {`{ endpoints(service: "a", environment: "b", from: "yesterday", to: "2026-08-22T11:00:00Z") { nextCursor } }`, "from must be"},
	} {
		t.Run(name, func(t *testing.T) {
			if data, failures := ask(t, journey{count: 1}, test.query); !strings.Contains(failures, test.message) {
				t.Errorf("data=%s errors=%s", data, failures)
			}
		})
	}
}

func TestStorageFailureHidesDetails(t *testing.T) {
	_, failures := ask(t, journey{failure: errors.New("database password")}, `{ endpoints(`+window+`) { nextCursor } }`)
	if !strings.Contains(failures, "temporarily unavailable") || strings.Contains(failures, "password") {
		t.Errorf("errors = %s", failures)
	}
}

func TestQueryAcceptsVariables(t *testing.T) {
	handler, err := graphql.Handler(journey{count: 1})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"query":"query($route: String!, $first: Int) { occurrences(service: \"a\", environment: \"b\", from: \"2026-08-22T12:00:00Z\", to: \"2026-08-22T13:00:00Z\", route: $route, first: $first) { items { route } } }","variables":{"route":"/orders","first":1}}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(body)))
	if !strings.Contains(response.Body.String(), `"items":[{"route":"/orders"}]`) {
		t.Errorf("response = %s", response.Body)
	}
}
