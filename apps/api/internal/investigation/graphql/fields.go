package graphql

import (
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	graphql "github.com/graphql-go/graphql"
)

func object(name string, fields graphql.Fields) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{Name: name, Fields: fields})
}

func pageType(name string, item graphql.Type) *graphql.Object {
	return object(name, graphql.Fields{
		"items":      {Type: graphql.NewList(item)},
		"nextCursor": {Type: graphql.String, Description: "Pass this value as after to read the next page. It is null on the last page."},
	})
}

// Durations and counters are Float because a GraphQL Int holds only 32 bits.

func endpointsField(read endpointPage) *graphql.Field {
	endpoint := object("Endpoint", graphql.Fields{
		"route":             {Type: graphql.String},
		"requests":          {Type: graphql.Int},
		"errors":            {Type: graphql.Int, Description: "Requests with an HTTP status from 500 to 599."},
		"averageDurationMs": {Type: graphql.Float},
	})
	return &graphql.Field{
		Type:        pageType("EndpointPage", endpoint),
		Description: "Endpoint summaries, those with most errors first.",
		Args:        withSelection(withPage(nil)),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			selection, err := parseSelection(params.Args)
			if err != nil {
				return nil, err
			}
			page, err := parsePage(params.Args)
			if err != nil {
				return nil, err
			}
			items, err := read(params.Context, selection, peek(page))
			if err != nil {
				return nil, unavailable(params.Context, err)
			}
			return pageOf(items, page, func(item investigation.EndpointSummary) map[string]any {
				return map[string]any{"route": item.Route, "requests": item.Requests, "errors": item.Errors, "averageDurationMs": milliseconds(item.AverageDuration)}
			}), nil
		},
	}
}

func diagnosticsField(reader any) *graphql.Field {
	return &graphql.Field{
		Description: "Ingestion outcomes counted since the server process started. A new restartId means that the counts began again from zero.",
		Type: object("PlatformDiagnostics", graphql.Fields{
			"restartId": {Type: graphql.String},
			"accepted":  {Type: graphql.Float, Description: "Records stored or recognized as a retransmission."},
			"rejected":  {Type: graphql.Float, Description: "Invalid or unsupported records."},
			"throttled": {Type: graphql.Float, Description: "Export requests refused because of capacity."},
			"dropped":   {Type: graphql.Float},
		}),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			source, ok := reader.(diagnosticsReader)
			if !ok {
				return map[string]any{"restartId": "unavailable"}, nil
			}
			value := source.Diagnostics(params.Context)
			return map[string]any{"restartId": value.RestartID, "accepted": value.Accepted, "rejected": value.Rejected, "throttled": value.Throttled, "dropped": value.Dropped}, nil
		},
	}
}

func occurrenceSummaryFields() graphql.Fields {
	return graphql.Fields{
		"traceId":      {Type: graphql.String},
		"spanId":       {Type: graphql.String},
		"parentSpanId": {Type: graphql.String},
		"route":        {Type: graphql.String},
		"method":       {Type: graphql.String},
		"status":       {Type: graphql.Int},
		"startedAt":    {Type: graphql.String},
		"durationMs":   {Type: graphql.Float},
	}
}

func occurrenceSummary(item investigation.Occurrence) map[string]any {
	return map[string]any{"traceId": item.TraceID, "spanId": item.SpanID, "parentSpanId": optional(item.ParentSpanID), "route": item.Route, "method": item.Method, "status": item.StatusCode, "startedAt": timestamp(item.StartedAt), "durationMs": milliseconds(item.Duration)}
}

func occurrencesField(reader journeyReader) *graphql.Field {
	return &graphql.Field{
		Type:        pageType("OccurrencePage", object("OccurrenceSummary", occurrenceSummaryFields())),
		Description: "Occurrences of errors on one route, newest first.",
		Args: withSelection(withPage(graphql.FieldConfigArgument{
			"route":  {Type: graphql.NewNonNull(graphql.String)},
			"status": {Type: graphql.Int, Description: "Only this HTTP status. By default every status from 500 to 599 is included."},
		})),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			selection, err := parseSelection(params.Args)
			if err != nil {
				return nil, err
			}
			page, err := parsePage(params.Args)
			if err != nil {
				return nil, err
			}
			route, err := parseText(params.Args, "route")
			if err != nil {
				return nil, err
			}
			status, filtered := params.Args["status"].(int)
			if filtered && (status < 100 || status > 599) {
				return nil, errors.New("status must be between 100 and 599")
			}
			items, err := reader.OccurrencePage(params.Context, selection, route, status, peek(page))
			if err != nil {
				return nil, unavailable(params.Context, err)
			}
			return pageOf(items, page, occurrenceSummary), nil
		},
	}
}

// openOccurrence is the source of the nested fields of one occurrence.
type openOccurrence struct {
	investigation.Occurrence
	selection investigation.Selection
}

func occurrenceField(reader journeyReader) *graphql.Field {
	attribute := object("Attribute", graphql.Fields{"key": {Type: graphql.String}, "value": {Type: graphql.String}})
	host := object("Host", graphql.Fields{"id": {Type: graphql.String}, "name": {Type: graphql.String}})

	fields := occurrenceSummaryFields()
	for name, field := range fields {
		field.Resolve = func(params graphql.ResolveParams) (any, error) {
			return occurrenceSummary(params.Source.(openOccurrence).Occurrence)[name], nil
		}
	}
	fields["attributes"] = &graphql.Field{Type: graphql.NewList(attribute), Resolve: func(params graphql.ResolveParams) (any, error) {
		return attributeList(params.Source.(openOccurrence).Attributes), nil
	}}
	fields["host"] = &graphql.Field{Type: host, Description: "Null when the operation did not identify its host.", Resolve: func(params graphql.ResolveParams) (any, error) {
		item := params.Source.(openOccurrence)
		if item.HostID == "" {
			return nil, nil
		}
		return map[string]any{"id": item.HostID, "name": optional(item.HostName)}, nil
	}}
	fields["logs"] = logsField(reader, attribute)
	fields["hostContext"] = hostContextField(reader, attribute)

	return &graphql.Field{
		Type:        object("Occurrence", fields),
		Description: "One occurrence, or null when the time window does not contain it.",
		Args: withSelection(graphql.FieldConfigArgument{
			"traceId": {Type: graphql.NewNonNull(graphql.String)},
			"spanId":  {Type: graphql.NewNonNull(graphql.String)},
		}),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			selection, err := parseSelection(params.Args)
			if err != nil {
				return nil, err
			}
			traceID, err := parseText(params.Args, "traceId")
			if err != nil {
				return nil, err
			}
			spanID, err := parseText(params.Args, "spanId")
			if err != nil {
				return nil, err
			}
			item, err := reader.Occurrence(params.Context, selection, traceID, spanID)
			if err != nil {
				return nil, unavailable(params.Context, err)
			}
			if item == nil {
				return nil, nil
			}
			return openOccurrence{Occurrence: *item, selection: selection}, nil
		},
	}
}

func logsField(reader journeyReader, attribute *graphql.Object) *graphql.Field {
	logEntry := object("Log", graphql.Fields{
		"timestamp":  {Type: graphql.String},
		"severity":   {Type: graphql.String},
		"message":    {Type: graphql.String},
		"attributes": {Type: graphql.NewList(attribute)},
	})
	return &graphql.Field{
		Type:        pageType("LogPage", logEntry),
		Description: "Logs with the identifiers of this occurrence inside the selected time window, oldest first.",
		Args:        withPage(graphql.FieldConfigArgument{"severity": {Type: graphql.String, Description: "Only logs with exactly this severity text."}}),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			occurrence := params.Source.(openOccurrence)
			page, err := parsePage(params.Args)
			if err != nil {
				return nil, err
			}
			severity, err := parseText(params.Args, "severity")
			if err != nil {
				return nil, err
			}
			items, err := reader.LogPage(params.Context, occurrence.selection, occurrence.TraceID, occurrence.SpanID, severity, peek(page))
			if err != nil {
				return nil, unavailable(params.Context, err)
			}
			return pageOf(items, page, func(item investigation.LogEntry) map[string]any {
				return map[string]any{"timestamp": timestamp(item.Timestamp), "severity": optional(item.Severity), "message": item.Message, "attributes": attributeList(item.Attributes)}
			}), nil
		},
	}
}

func hostContextField(reader journeyReader, attribute *graphql.Object) *graphql.Field {
	measurement := object("Measurement", graphql.Fields{
		"name":       {Type: graphql.String},
		"unit":       {Type: graphql.String},
		"value":      {Type: graphql.Float},
		"timestamp":  {Type: graphql.String},
		"attributes": {Type: graphql.NewList(attribute)},
	})
	hostMeasurements := object("HostMeasurements", graphql.Fields{
		"id":           {Type: graphql.String},
		"name":         {Type: graphql.String},
		"measurements": {Type: graphql.NewList(measurement)},
	})
	return &graphql.Field{
		Type: object("HostContext", graphql.Fields{
			"state":      {Type: graphql.String, Description: "available, stale when only older measurements exist, or missing."},
			"hosts":      {Type: graphql.NewList(hostMeasurements)},
			"nextCursor": {Type: graphql.String, Description: "Pass this value as after to read further measurements. The last host can continue on the next page."},
		}),
		Description: "Host measurements from five minutes before to five minutes after the start of this occurrence. They come from its host or, when it did not identify one, from every host of the service. The page size counts measurements.",
		Args:        withPage(nil),
		Resolve: func(params graphql.ResolveParams) (any, error) {
			occurrence := params.Source.(openOccurrence)
			page, err := parsePage(params.Args)
			if err != nil {
				return nil, err
			}
			state, items, err := reader.HostContextPage(params.Context, occurrence.selection.Service, occurrence.selection.Environment, occurrence.HostID, occurrence.StartedAt, investigation.HostContextWindow, peek(page))
			if err != nil {
				return nil, unavailable(params.Context, err)
			}
			items, next := cut(items, page)
			return map[string]any{"state": state, "hosts": groupByHost(items), "nextCursor": next}, nil
		},
	}
}

// groupByHost expects the measurements of each host to be adjacent.
func groupByHost(items []investigation.HostContext) []map[string]any {
	hosts := []map[string]any{}
	for start := 0; start < len(items); {
		end := start
		measurements := []map[string]any{}
		for ; end < len(items) && items[end].HostID == items[start].HostID; end++ {
			item := items[end]
			measurements = append(measurements, map[string]any{"name": item.Name, "unit": item.Unit, "value": item.Value, "timestamp": timestamp(item.Timestamp), "attributes": attributeList(item.Attributes)})
		}
		hosts = append(hosts, map[string]any{"id": items[start].HostID, "name": optional(items[start].HostName), "measurements": measurements})
		start = end
	}
	return hosts
}

func attributeList(attributes map[string]string) []map[string]any {
	result := make([]map[string]any, 0, len(attributes))
	for _, key := range slices.Sorted(maps.Keys(attributes)) {
		result = append(result, map[string]any{"key": key, "value": attributes[key]})
	}
	return result
}

func milliseconds(duration time.Duration) float64 {
	return float64(duration) / float64(time.Millisecond)
}

func timestamp(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

// optional maps an empty string to GraphQL null.
func optional(value string) any {
	if value == "" {
		return nil
	}
	return value
}
