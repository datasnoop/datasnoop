// Command datasnoop runs the DataSnoop server: OTLP/gRPC ingestion,
// investigation queries, health checks and retention in one process.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion"
	ingestionpostgres "github.com/datasnoop/datasnoop/apps/api/internal/ingestion/postgres"
	"github.com/datasnoop/datasnoop/apps/api/internal/ingestion/receiver"
	"github.com/datasnoop/datasnoop/apps/api/internal/investigation/graphql"
	investigationpostgres "github.com/datasnoop/datasnoop/apps/api/internal/investigation/postgres"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/access"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/config"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/health"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/migration"
	"github.com/datasnoop/datasnoop/apps/api/internal/platform/retention"
	"github.com/datasnoop/datasnoop/apps/api/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	_ "google.golang.org/grpc/encoding/gzip" // The ingestion contract accepts gzip.
)

const (
	connectTimeout    = 10 * time.Second
	readinessTimeout  = 2 * time.Second
	queryTimeout      = 15 * time.Second
	shutdownTimeout   = 10 * time.Second
	retentionInterval = time.Hour
)

var ingestionLimits = ingestion.ProcessorConfig{AdmissionLimit: 64, QueueLimit: 64, Workers: 4, PersistenceTimeout: 5 * time.Second}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// A second signal ends the process without waiting for the graceful shutdown.
	context.AfterFunc(ctx, stop)
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "datasnoop: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	settings, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	pool, err := openDatabase(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	processor, err := ingestion.NewProcessor(ingestionLimits, ingestionpostgres.New(pool))
	if err != nil {
		return err
	}
	defer processor.Close()
	sink := receiver.NewProcessingSink(processor)
	grpcServer, err := newGRPCServer(settings, sink)
	if err != nil {
		return err
	}
	policy := retention.NewStore()
	if _, err := policy.Set(true, settings.Retention.Duration); err != nil {
		return err
	}
	routes, err := httpRoutes(pool, sink, policy)
	if err != nil {
		return err
	}
	httpServer := &http.Server{Handler: newHTTPHandler(settings.QueryToken, routes), TLSConfig: settings.TLS.Clone(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}

	grpcListener, err := net.Listen("tcp", settings.GRPCAddress)
	if err != nil {
		return fmt.Errorf("open the address set in %s: %w", config.GRPCAddress, err)
	}
	defer grpcListener.Close()
	httpListener, err := net.Listen("tcp", settings.HTTPAddress)
	if err != nil {
		return fmt.Errorf("open the address set in %s: %w", config.HTTPAddress, err)
	}
	defer httpListener.Close()

	stopRetention, err := retention.NewPoolRunner(pool, policy.Get).Schedule(ctx, retentionInterval)
	if err != nil {
		return err
	}
	defer stopRetention()

	slog.Info("DataSnoop is running", "grpc", grpcListener.Addr().String(), "http", httpListener.Addr().String(), "tls", settings.TLS != nil, "retention", settings.Retention.Duration.String())
	return serve(ctx, grpcServer, grpcListener, httpServer, httpListener)
}

func openDatabase(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open the database set in %s: %w", config.DatabaseURL, err)
	}
	connectContext, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := pool.Ping(connectContext); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to the database set in %s: %w", config.DatabaseURL, err)
	}
	if err := migration.Apply(ctx, pool, migrations.Files); err != nil {
		pool.Close()
		return nil, fmt.Errorf("prepare the database schema: %w", err)
	}
	return pool, nil
}

func newGRPCServer(settings config.Config, sink receiver.Sink) (*grpc.Server, error) {
	telemetryReceiver, err := receiver.New(settings.IngestionToken, sink)
	if err != nil {
		return nil, err
	}
	var options []grpc.ServerOption
	if settings.TLS != nil {
		options = append(options, grpc.Creds(credentials.NewTLS(settings.TLS)))
	}
	server := grpc.NewServer(options...)
	receiver.Register(server, telemetryReceiver)
	return server, nil
}

// httpRoute is one entry of the HTTP interface. It requires the query token
// unless it is marked as public.
type httpRoute struct {
	pattern string
	handler http.Handler
	public  bool
}

// httpRoutes lists every HTTP route of the server. The request collection in
// tools/insomnia must have a request for each of them.
func httpRoutes(pool *pgxpool.Pool, sink *receiver.ProcessingSink, policy *retention.Store) ([]httpRoute, error) {
	queries, err := graphql.Handler(investigationSource{Reader: investigationpostgres.New(pool), sink: sink})
	if err != nil {
		return nil, err
	}
	checks := health.Handler(func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, readinessTimeout)
		defer cancel()
		return pool.Ping(ctx)
	})
	return []httpRoute{
		{pattern: health.LivePattern, handler: checks, public: true},
		{pattern: health.ReadyPattern, handler: checks, public: true},
		{pattern: "/graphql", handler: queries},
		{pattern: "/retention", handler: policy.Handler()},
	}, nil
}

func newHTTPHandler(queryToken string, routes []httpRoute) *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range routes {
		handler := route.handler
		if !route.public {
			handler = access.RequireToken(queryToken, http.TimeoutHandler(handler, queryTimeout, "the request took too long"))
		}
		mux.Handle(route.pattern, handler)
	}
	return mux
}

// investigationSource answers queries from stored telemetry and from the
// ingestion counters of this process.
type investigationSource struct {
	*investigationpostgres.Reader
	sink *receiver.ProcessingSink
}

func (source investigationSource) Diagnostics(context.Context) graphql.Diagnostics {
	return graphql.Diagnostics(source.sink.Snapshot())
}

// serve runs both servers until ctx ends or one of them fails, then lets
// requests in progress finish within shutdownTimeout.
func serve(ctx context.Context, grpcServer *grpc.Server, grpcListener net.Listener, httpServer *http.Server, httpListener net.Listener) error {
	failures := make(chan error, 2)
	go func() { failures <- grpcServer.Serve(grpcListener) }()
	go func() {
		if httpServer.TLSConfig != nil {
			failures <- httpServer.ServeTLS(httpListener, "", "")
			return
		}
		failures <- httpServer.Serve(httpListener)
	}()
	var failure error
	select {
	case <-ctx.Done():
		slog.Info("DataSnoop is stopping")
	case failure = <-failures:
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	drained := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(drained)
	}()
	if err := httpServer.Shutdown(shutdownContext); err != nil {
		failure = errors.Join(failure, fmt.Errorf("stop queries: %w", err), httpServer.Close())
	}
	select {
	case <-drained:
	case <-shutdownContext.Done():
		grpcServer.Stop()
		<-drained
	}
	return failure
}
