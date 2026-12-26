// Package health exposes independent process liveness and dependency readiness.
package health

import (
	"context"
	"net/http"
)

// Patterns of the routes that Handler answers.
const (
	LivePattern  = "GET /health/live"
	ReadyPattern = "GET /health/ready"
)

type Readiness func(context.Context) error

func Handler(ready Readiness) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(LivePattern, func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc(ReadyPattern, func(writer http.ResponseWriter, request *http.Request) {
		if ready != nil && ready(request.Context()) != nil {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writer.WriteHeader(http.StatusOK)
	})
	return mux
}
