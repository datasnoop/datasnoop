// Package graphql exposes product-oriented investigation queries.
package graphql

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	graphql "github.com/graphql-go/graphql"
)

type endpointReader interface {
	Endpoints(context.Context, string, string, time.Time, time.Time) ([]investigation.EndpointSummary, error)
}

// journeyReader reads bounded pages for the whole investigation journey.
type journeyReader interface {
	EndpointPage(context.Context, investigation.Selection, investigation.Page) ([]investigation.EndpointSummary, error)
	OccurrencePage(ctx context.Context, selection investigation.Selection, route string, status int, page investigation.Page) ([]investigation.Occurrence, error)
	Occurrence(ctx context.Context, selection investigation.Selection, traceID, spanID string) (*investigation.Occurrence, error)
	LogPage(ctx context.Context, selection investigation.Selection, traceID, spanID, severity string, page investigation.Page) ([]investigation.LogEntry, error)
	HostContextPage(ctx context.Context, service, environment, hostID string, at time.Time, window time.Duration, page investigation.Page) (string, []investigation.HostContext, error)
}

type Diagnostics struct {
	RestartID                              string
	Accepted, Rejected, Throttled, Dropped uint64
}
type diagnosticsReader interface {
	Diagnostics(context.Context) Diagnostics
}

// Handler answers GraphQL queries over HTTP POST. The schema offers the
// occurrence queries only when reader also implements journeyReader, and
// diagnostics report "unavailable" unless it implements diagnosticsReader.
func Handler(reader endpointReader) (http.Handler, error) {
	fields := graphql.Fields{
		"endpoints":           endpointsField(endpointPages(reader)),
		"platformDiagnostics": diagnosticsField(reader),
	}
	if journey, ok := reader.(journeyReader); ok {
		fields["occurrences"] = occurrencesField(journey)
		fields["occurrence"] = occurrenceField(journey)
	}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: fields})})
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method must be POST", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1<<20)).Decode(&payload); err != nil {
			http.Error(writer, "invalid GraphQL request", http.StatusBadRequest)
			return
		}
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: payload.Query, OperationName: payload.OperationName, VariableValues: payload.Variables, Context: request.Context()})
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(result)
	}), nil
}

type endpointPage func(context.Context, investigation.Selection, investigation.Page) ([]investigation.EndpointSummary, error)

// endpointPages prefers pages read by the database over slicing a full result.
func endpointPages(reader endpointReader) endpointPage {
	if journey, ok := reader.(journeyReader); ok {
		return journey.EndpointPage
	}
	return func(ctx context.Context, selection investigation.Selection, page investigation.Page) ([]investigation.EndpointSummary, error) {
		items, err := reader.Endpoints(ctx, selection.Service, selection.Environment, selection.From, selection.To)
		if err != nil {
			return nil, err
		}
		start := min(page.Offset, len(items))
		return items[start:min(start+page.Limit, len(items))], nil
	}
}
