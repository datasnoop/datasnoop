package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/platform/config"
	"github.com/datasnoop/datasnoop/apps/api/internal/requestcollection"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"google.golang.org/grpc"
)

const collectionDirectory = "../../../../tools/insomnia/"

var errFragment = errors.New("the check does not follow GraphQL fragments")

func loadCollection(t *testing.T) requestcollection.Collection {
	t.Helper()
	collection, err := requestcollection.Load(collectionDirectory + "datasnoop.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return collection
}

func splitPattern(pattern string) (method, path string) {
	if method, path, ok := strings.Cut(pattern, " "); ok {
		return method, path
	}
	return http.MethodGet, pattern
}

func TestCollectionCoversTheServerInterfaces(t *testing.T) {
	routes, grpcServer := newInterfaces(t)
	for _, problem := range collectionProblems(t, loadCollection(t), routes, grpcServer) {
		t.Error(problem)
	}
}

func TestCollectionStartsWithItsType(t *testing.T) {
	content, err := os.ReadFile(collectionDirectory + "datasnoop.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "datasnoop.yaml")
	if err := os.WriteFile(path, append([]byte("# A leading comment.\n"), content...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := requestcollection.Load(path); err == nil || !strings.Contains(err.Error(), `must start with "type: "`) {
		t.Errorf("error = %v, want one about the start of the file", err)
	}
}

// Each case is a drift between the server and the collection.
func TestCollectionCheckNamesTheDrift(t *testing.T) {
	without := func(name string) func(*requestcollection.Collection) {
		return func(collection *requestcollection.Collection) {
			collection.Requests = slices.DeleteFunc(collection.Requests, func(request requestcollection.Request) bool { return request.Name == name })
		}
	}
	replace := func(name, old, new string) func(*requestcollection.Collection) {
		return func(collection *requestcollection.Collection) {
			for index := range collection.Requests {
				if request := &collection.Requests[index]; request.Name == name {
					request.URL = strings.ReplaceAll(request.URL, old, new)
					request.GRPCMethod = strings.ReplaceAll(request.GRPCMethod, old, new)
					request.Body = strings.ReplaceAll(request.Body, old, new)
				}
			}
		}
	}
	for name, test := range map[string]struct {
		change func(*requestcollection.Collection)
		want   string
	}{
		"route without a request":         {without("Show retention"), "no request uses the HTTP route /retention"},
		"query without a request":         {without("Show ingestion outcomes"), "no request uses the GraphQL field Query.platformDiagnostics"},
		"result field without a request":  {replace("Show ingestion outcomes", "throttled", ""), "no request uses the GraphQL field PlatformDiagnostics.throttled"},
		"argument without a request":      {replace("List failed operations with one status, second page", ", status: $status", ""), "no request uses the GraphQL argument Query.occurrences(status)"},
		"argument without a value":        {replace("List failed operations with one status, second page", `"status": 500`, `"status": null`), "no request uses the GraphQL argument Query.occurrences(status)"},
		"nested argument without request": {replace("Open the failed operation, more error logs and measurements", "severity: $severity, ", ""), "no request uses the GraphQL argument Occurrence.logs(severity)"},
		"gRPC method without a request":   {without("Send logs"), "no request uses the gRPC method /opentelemetry.proto.collector.logs.v1.LogsService/Export"},
		"removed route":                   {replace("Show retention", "/retention", "/removed"), `request "Show retention": the server has no HTTP route`},
		"removed field":                   {replace("List endpoints", "averageDurationMs", "averageDurationNs"), `request "List endpoints": Cannot query field "averageDurationNs"`},
		"removed argument":                {replace("List endpoints", "from: $from", "since: $from"), `request "List endpoints": Unknown argument "since"`},
		"removed gRPC method":             {replace("Send logs", "/Export", "/Removed"), `request "Send logs": the server has no gRPC method`},
		"removed message field":           {replace("Send logs", "severity_text", "severity_word"), `request "Send logs": `},
		"field name Insomnia ignores":     {replace("Send logs", "severity_text", "severityText"), `request "Send logs": field "severityText"`},
		"variable without a value":        {func(collection *requestcollection.Collection) { delete(collection.Environment, "host_id") }, `the environment has no value "host_id"`},
		"template the replay cannot read": {replace("Send logs", "{% now 'millis', '' %}", "{% uuid 'v4' %}"), `request "Send logs": unsupported template`},
	} {
		t.Run(name, func(t *testing.T) {
			routes, grpcServer := newInterfaces(t)
			collection := loadCollection(t)
			test.change(&collection)
			problems := strings.Join(collectionProblems(t, collection, routes, grpcServer), "\n")
			if !strings.Contains(problems, test.want) {
				t.Errorf("problems = %q, want %q among them", problems, test.want)
			}
		})
	}
}

// collectionProblems reports requests that the server does not offer and
// interfaces that no request uses. Requests that the server must refuse do not
// count as use.
func collectionProblems(t *testing.T, collection requestcollection.Collection, routes []httpRoute, grpcServer *grpc.Server) []string {
	t.Helper()
	handler := newHTTPHandler(testQueryToken, routes)
	schema := readSchema(t, handler)
	unused := schema.interfaces()
	for _, route := range routes {
		unused["HTTP route "+route.pattern] = true
	}
	for service, info := range grpcServer.GetServiceInfo() {
		for _, method := range info.Methods {
			unused["gRPC method /"+service+"/"+method.Name] = true
		}
	}

	var problems []string
	for _, request := range collection.Requests {
		report := func(format string, values ...any) {
			problems = append(problems, fmt.Sprintf("request %q: ", request.Name)+fmt.Sprintf(format, values...))
		}
		use := func(name string) {
			if !request.Rejected {
				delete(unused, name)
			}
		}
		rendered, err := request.Render(collection.Environment, time.Now())
		if err != nil {
			report("%v", err)
			continue
		}
		if rendered.GRPCMethod != "" {
			service, method, _ := strings.Cut(strings.TrimPrefix(rendered.GRPCMethod, "/"), "/")
			if !slices.ContainsFunc(grpcServer.GetServiceInfo()[service].Methods, func(info grpc.MethodInfo) bool { return info.Name == method }) {
				report("the server has no gRPC method %s", rendered.GRPCMethod)
				continue
			}
			use("gRPC method " + rendered.GRPCMethod)
			if _, _, err := rendered.Messages(); err != nil {
				report("%v", err)
			}
			continue
		}
		_, pattern := handler.Handler(httptest.NewRequest(rendered.HTTPMethod, rendered.URL, nil))
		if pattern == "" {
			report("the server has no HTTP route %s %s", rendered.HTTPMethod, rendered.URL)
			continue
		}
		use("HTTP route " + pattern)
		if pattern == "/graphql" {
			used, err := schema.check(t, handler, rendered.Body)
			if err != nil {
				report("%v", err)
			}
			for _, name := range used {
				use(name)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(unused)) {
		problems = append(problems, "no request uses the "+name)
	}
	return problems
}

// typeReference is a GraphQL type, wrapped once per list or non-null marker.
type typeReference struct {
	Name   string
	OfType *typeReference
}

func (reference typeReference) base() string {
	for reference.OfType != nil {
		reference = *reference.OfType
	}
	return reference.Name
}

type schemaField struct {
	Name string
	Args []struct{ Name string }
	Type typeReference
}

type graphqlSchema struct {
	query string
	types map[string][]schemaField
}

func post(t *testing.T, handler http.Handler, payload map[string]any) (json.RawMessage, []string) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(string(body)))
	request.Header.Set("Authorization", "Bearer "+testQueryToken)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	var response struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	content, _ := io.ReadAll(recorder.Body)
	if err := json.Unmarshal(content, &response); err != nil {
		t.Fatalf("GraphQL response %d %q: %v", recorder.Code, content, err)
	}
	messages := make([]string, len(response.Errors))
	for index, failure := range response.Errors {
		messages[index] = failure.Message
	}
	return response.Data, messages
}

func readSchema(t *testing.T, handler http.Handler) graphqlSchema {
	t.Helper()
	data, failures := post(t, handler, map[string]any{"query": `{ __schema {
		queryType { name }
		types { name fields(includeDeprecated: true) { name args { name } type { name ofType { name ofType { name ofType { name } } } } } }
	} }`})
	if len(failures) > 0 {
		t.Fatalf("introspection errors = %v", failures)
	}
	var result struct {
		Schema struct {
			QueryType struct{ Name string }
			Types     []struct {
				Name   string
				Fields []schemaField
			}
		} `json:"__schema"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	schema := graphqlSchema{query: result.Schema.QueryType.Name, types: map[string][]schemaField{}}
	for _, item := range result.Schema.Types {
		schema.types[item.Name] = item.Fields
	}
	return schema
}

func fieldName(parent, field string) string { return "GraphQL field " + parent + "." + field }
func argumentName(parent, field, argument string) string {
	return "GraphQL argument " + parent + "." + field + "(" + argument + ")"
}

// interfaces lists every field and argument that a query can reach.
func (schema graphqlSchema) interfaces() map[string]bool {
	names, visited := map[string]bool{}, map[string]bool{}
	var visit func(string)
	visit = func(parent string) {
		if visited[parent] {
			return
		}
		visited[parent] = true
		for _, field := range schema.types[parent] {
			names[fieldName(parent, field.Name)] = true
			for _, argument := range field.Args {
				names[argumentName(parent, field.Name, argument.Name)] = true
			}
			visit(field.Type.base())
		}
	}
	visit(schema.query)
	return names
}

// check validates a GraphQL request body with the server's own schema and
// returns the fields and arguments that it uses.
func (schema graphqlSchema) check(t *testing.T, handler http.Handler, body string) ([]string, error) {
	t.Helper()
	var payload struct {
		Query     string
		Variables map[string]any
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return nil, err
	}
	// The server validates the whole document before it looks for the operation,
	// so an unknown name keeps the query from running.
	const unknown = "NeverExecuted"
	_, failures := post(t, handler, map[string]any{"query": payload.Query, "operationName": unknown})
	if want := fmt.Sprintf("Unknown operation named %q.", unknown); !slices.Equal(failures, []string{want}) {
		return nil, errors.New(strings.Join(failures, "; "))
	}
	document, err := parser.Parse(parser.ParseParams{Source: payload.Query})
	if err != nil {
		return nil, err
	}

	var used []string
	var visit func(string, *ast.SelectionSet) error
	visit = func(parent string, selections *ast.SelectionSet) error {
		if selections == nil {
			return nil
		}
		for _, selection := range selections.Selections {
			field, ok := selection.(*ast.Field)
			if !ok {
				return errFragment
			}
			used = append(used, fieldName(parent, field.Name.Value))
			for _, argument := range field.Arguments {
				if name, ok := argument.Value.(*ast.Variable); ok && payload.Variables[name.Name.Value] == nil {
					continue
				}
				used = append(used, argumentName(parent, field.Name.Value, argument.Name.Value))
			}
			for _, definition := range schema.types[parent] {
				if definition.Name == field.Name.Value {
					if err := visit(definition.Type.base(), field.SelectionSet); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	for _, definition := range document.Definitions {
		operation, ok := definition.(*ast.OperationDefinition)
		if !ok {
			return nil, errFragment
		}
		if err := visit(schema.query, operation.SelectionSet); err != nil {
			return nil, err
		}
	}
	return used, nil
}

func TestCollectionTargetsALocalServer(t *testing.T) {
	collection := loadCollection(t)
	defaults, err := config.Load(func(name string) string {
		return map[string]string{
			config.DatabaseURL:    "postgres://127.0.0.1:1/none",
			config.IngestionToken: collection.Environment["ingestion_token"],
			config.QueryToken:     collection.Environment["query_token"],
		}[name]
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"http_url":        "http://" + defaults.HTTPAddress,
		"grpc_url":        "grpc://" + defaults.GRPCAddress,
		"ingestion_token": "local-ingestion-token",
		"query_token":     "local-query-token",
	} {
		if got := collection.Environment[name]; got != want {
			t.Errorf("environment value %s = %q, want %q", name, got, want)
		}
	}

	// Addresses and tokens can then be replaced in the environment alone.
	for _, request := range collection.Requests {
		if request.GRPCMethod != "" && request.URL != "{{ _.grpc_url }}" || request.GRPCMethod == "" && !strings.HasPrefix(request.URL, "{{ _.http_url }}/") {
			t.Errorf("request %q does not take its address from the environment: %s", request.Name, request.URL)
		}
		for _, header := range request.Headers {
			if name := strings.ToLower(header.Name); name != "authorization" && name != "x-datasnoop-token" {
				continue
			}
			if token := strings.TrimPrefix(header.Value, "Bearer "); token != "{{ _.query_token }}" && token != "{{ _.ingestion_token }}" {
				t.Errorf("request %q does not take its token from the environment", request.Name)
			}
		}
	}
}

func TestProtoFilesMatchTheOTLPModule(t *testing.T) {
	recorded, err := os.ReadFile(collectionDirectory + "proto/VERSION")
	if err != nil {
		t.Fatal(err)
	}
	const module = "go.opentelemetry.io/proto/otlp"
	used, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}", module).Output()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(string(recorded)), strings.TrimSpace(string(used)); got != want {
		t.Errorf("tools/insomnia/proto holds the definitions of %s, but the server uses %s %s; update them as described in tools/insomnia/README.md", got, module, want)
	}
}
