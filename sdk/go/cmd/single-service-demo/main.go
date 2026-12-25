// Command single-service-demo runs a small instrumented application that sends
// the canonical incident, one successful and two failing requests, to DataSnoop.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	datasnoop "github.com/datasnoop/datasnoop/sdk/go"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	client, err := datasnoop.Bootstrap(context.Background(), datasnoop.Config{
		ServiceName: "checkout",
		Endpoint:    cmp.Or(os.Getenv("DATASNOOP_ENDPOINT"), "http://127.0.0.1:4317"),
		Token:       os.Getenv("DATASNOOP_INGESTION_TOKEN"),
	})
	if err != nil {
		return err
	}
	logger := slog.New(client.LogHandler(slog.NewTextHandler(io.Discard, nil)))
	sendIncident(logger)

	// CPU utilization is measured over an interval.
	time.Sleep(time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = client.Shutdown(ctx)
	// Shutdown reports its own flush; Stats also has what was lost before it.
	if stats := client.Stats(); err != nil || stats != (datasnoop.Stats{}) {
		return errors.Join(err, fmt.Errorf("telemetry was dropped: %+v", stats))
	}
	fmt.Println("Sent one successful and two failing requests of service checkout.")
	return nil
}

func sendIncident(logger *slog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /orders/{orderID}", func(writer http.ResponseWriter, request *http.Request) {
		logger.ErrorContext(request.Context(), "payment provider failed",
			slog.Group("payment", "attempt", 1, "reference", ""),
			// Longer than ingestion accepts, so the SDK shortens it.
			"response", strings.Repeat("upstream timeout; ", 300))
		http.Error(writer, "payment failed", http.StatusInternalServerError)
	})
	application := httptest.NewServer(datasnoop.HTTP(mux, func(request *http.Request) string {
		if strings.HasPrefix(request.URL.Path, "/orders/") {
			return "/orders/:orderID"
		}
		return request.URL.Path
	}))
	// Close waits until every handler, and so every operation, has finished.
	defer application.Close()

	for _, path := range []string{"/health", "/orders/1001", "/orders/1002"} {
		response, err := application.Client().Get(application.URL + path)
		if err != nil {
			logger.Error("demonstration request failed", "error", err)
			continue
		}
		_ = response.Body.Close()
	}
}
