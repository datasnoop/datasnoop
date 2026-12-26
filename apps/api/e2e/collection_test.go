//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/requestcollection"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestRequestCollection sends the Insomnia collection in the order of its file.
// Only the addresses and tokens change, as for a user with another server.
func TestRequestCollection(t *testing.T) {
	collection, err := requestcollection.Load("../../../tools/insomnia/datasnoop.yaml")
	if err != nil {
		t.Fatal(err)
	}
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	environment := collection.Environment
	environment["http_url"] = server.address("")
	environment["grpc_url"] = "grpc://" + server.settings["DATASNOOP_GRPC_ADDRESS"]
	environment["ingestion_token"], environment["query_token"] = ingestionToken, queryToken

	responses := map[string]string{}
	rejected := 0
	for _, request := range collection.Requests {
		rendered, err := request.Render(environment, time.Now())
		if err != nil {
			t.Fatalf("%s: %v", request.Name, err)
		}
		refused, body, err := server.replay(rendered)
		switch {
		case err != nil:
			t.Errorf("%s: %v", request.Name, err)
		case refused != request.Rejected:
			t.Errorf("%s: refused for its token = %t, want %t", request.Name, refused, request.Rejected)
		}
		if request.Rejected {
			rejected++
		}
		responses[request.Name] = body
	}
	if rejected == 0 {
		t.Error("the collection has no request with rejected credentials")
	}

	var endpoints endpointsResult
	decode(t, responses["List endpoints"], &endpoints)
	if items := endpoints.Endpoints.Items; len(items) != 2 || items[0].Route != environment["route"] || items[0].Requests != 3 || items[0].Errors != 2 {
		t.Errorf("endpoints = %+v", items)
	}
	var occurrences occurrencesResult
	decode(t, responses["List failed operations"], &occurrences)
	if items := occurrences.Occurrences.Items; len(items) != 2 {
		t.Errorf("failed operations = %+v", items)
	}
	var opened occurrenceResult
	decode(t, responses["Open the failed operation"], &opened)
	item := opened.Occurrence
	if item == nil {
		t.Fatal("the failed operation was not found")
	}
	if item.Route != environment["route"] || item.Status != http.StatusInternalServerError || item.Host == nil || item.Host.ID != environment["host_id"] {
		t.Errorf("failed operation = %+v", item)
	}
	if !strings.Contains(strings.Join(messages(opened), "\n"), "payment failed") {
		t.Errorf("logs of the failed operation = %v", messages(opened))
	}
	if hosts := item.HostContext.Hosts; item.HostContext.State != "available" || len(hosts) != 1 || len(hosts[0].Measurements) != 3 {
		t.Errorf("host context of the failed operation = %+v", item.HostContext)
	}
}

func decode(t *testing.T, body string, data any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), &struct{ Data any }{data}); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
}

// replay sends a request and reports whether the server refused its token. Any
// other failure, and any answer without data, is an error.
func (server *server) replay(request requestcollection.Request) (refused bool, body string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), waitLimit)
	defer cancel()
	if request.GRPCMethod != "" {
		message, response, err := request.Messages()
		if err != nil {
			return false, "", err
		}
		for _, header := range request.Headers {
			ctx = metadata.AppendToOutgoingContext(ctx, header.Name, header.Value)
		}
		if err := server.telemetry.Invoke(ctx, request.GRPCMethod, message, response); err != nil {
			return status.Code(err) == codes.Unauthenticated, "", unlessUnauthenticated(err)
		}
		// Rejected records are the only content of an export response.
		content, err := protojson.Marshal(response)
		if err == nil && strings.Contains(string(content), "rejected") {
			err = fmt.Errorf("response = %s", content)
		}
		return false, string(content), err
	}

	message, err := http.NewRequestWithContext(ctx, request.HTTPMethod, request.URL, strings.NewReader(request.Body))
	if err != nil {
		return false, "", err
	}
	for _, header := range request.Headers {
		message.Header.Add(header.Name, header.Value)
	}
	response, err := server.client.Do(message)
	if err != nil {
		return false, "", err
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return false, "", err
	}
	if response.StatusCode == http.StatusUnauthorized {
		return true, string(content), nil
	}
	if response.StatusCode != http.StatusOK {
		return false, string(content), fmt.Errorf("status = %d, body = %s", response.StatusCode, content)
	}
	if len(content) > 0 {
		var value any
		if err := json.Unmarshal(content, &value); err != nil {
			return false, string(content), err
		}
		if path := missingData("response", value); path != "" {
			return false, string(content), fmt.Errorf("%s has no data: %s", path, content)
		}
	}
	return false, string(content), nil
}

func unlessUnauthenticated(err error) error {
	if status.Code(err) == codes.Unauthenticated {
		return nil
	}
	return err
}

// missingData returns the path of the first empty list, null or GraphQL error.
// Only the cursor of a last page may be null.
func missingData(path string, value any) string {
	switch value := value.(type) {
	case nil:
		return path
	case []any:
		if len(value) == 0 {
			return path
		}
		for index, item := range value {
			if missing := missingData(fmt.Sprintf("%s[%d]", path, index), item); missing != "" {
				return missing
			}
		}
	case map[string]any:
		for name, item := range value {
			if name == "errors" && path == "response" {
				return path
			}
			if name == "nextCursor" && item == nil {
				continue
			}
			if missing := missingData(path+"."+name, item); missing != "" {
				return missing
			}
		}
	}
	return ""
}
