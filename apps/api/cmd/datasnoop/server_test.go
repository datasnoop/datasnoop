package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion/receiver"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/config"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/retention"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

const (
	testIngestionToken = "test-ingestion-token"
	testQueryToken     = "test-query-token"
)

// newInterfaces builds both servers as run does, with a database that is
// unavailable.
func newInterfaces(t *testing.T) ([]httpRoute, *grpc.Server) {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://127.0.0.1:1/none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	sink := receiver.NewProcessingSink(nil)
	routes, err := httpRoutes(pool, sink, retention.NewStore())
	if err != nil {
		t.Fatal(err)
	}
	grpcServer, err := newGRPCServer(config.Config{IngestionToken: testIngestionToken}, sink)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(grpcServer.Stop)
	return routes, grpcServer
}

func TestOnlyHealthRoutesAreOpen(t *testing.T) {
	routes, _ := newInterfaces(t)
	handler := newHTTPHandler(testQueryToken, routes)
	var open []string
	for _, route := range routes {
		method, path := splitPattern(route.pattern)
		status := func(authorization string) int {
			request := httptest.NewRequest(method, path, nil)
			if authorization != "" {
				request.Header.Set("Authorization", authorization)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			return response.Code
		}
		if status("") != http.StatusUnauthorized {
			open = append(open, path)
			continue
		}
		if code := status("Bearer " + testIngestionToken); code != http.StatusUnauthorized {
			t.Errorf("%s with a wrong token: status = %d, want 401", route.pattern, code)
		}
		if code := status("Bearer " + testQueryToken); code == http.StatusUnauthorized {
			t.Errorf("%s refuses the query token", route.pattern)
		}
	}
	if want := []string{"/health/live", "/health/ready"}; !slices.Equal(open, want) {
		t.Errorf("routes open without a token = %v, want %v", open, want)
	}
}
