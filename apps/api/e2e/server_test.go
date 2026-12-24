//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const (
	ingestionToken = "e2e-ingestion-token"
	queryToken     = "e2e-query-token"
	waitLimit      = 30 * time.Second
)

func requireEnvironment(t *testing.T, name string) string {
	t.Helper()
	value := os.Getenv(name)
	if value == "" {
		t.Fatalf("%s is not set; run make e2e-test", name)
	}
	return value
}

// newDatabase creates an empty database and returns its URL and a connection
// to it.
func newDatabase(t *testing.T) (string, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	address, err := url.Parse(requireEnvironment(t, "DATASNOOP_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	admin, err := pgxpool.New(ctx, address.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	name := fmt.Sprintf("e2e_%d", time.Now().UnixNano())
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	address.Path = "/" + name
	pool, err := pgxpool.New(ctx, address.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return address.String(), pool
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func command(t *testing.T, settings map[string]string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	process := exec.Command(requireEnvironment(t, "DATASNOOP_E2E_SERVER"))
	process.Env = []string{}
	for name, value := range settings {
		process.Env = append(process.Env, name+"="+value)
	}
	output := &bytes.Buffer{}
	process.Stdout, process.Stderr = output, output
	return process, output
}

type server struct {
	t         *testing.T
	settings  map[string]string
	roots     *x509.CertPool
	process   *exec.Cmd
	output    *bytes.Buffer
	client    *http.Client
	telemetry *grpc.ClientConn
}

// startServer runs the server and waits until it is ready. Settings override
// the defaults of this harness. A server with a certificate needs its roots.
func startServer(t *testing.T, databaseURL string, overrides map[string]string, roots *x509.CertPool) *server {
	t.Helper()
	settings := map[string]string{
		"DATASNOOP_DATABASE_URL":    databaseURL,
		"DATASNOOP_INGESTION_TOKEN": ingestionToken,
		"DATASNOOP_QUERY_TOKEN":     queryToken,
		"DATASNOOP_GRPC_ADDRESS":    freeAddress(t),
		"DATASNOOP_HTTP_ADDRESS":    freeAddress(t),
	}
	for name, value := range overrides {
		settings[name] = value
	}
	running := &server{t: t, settings: settings, roots: roots}
	running.start()
	t.Cleanup(running.stop)
	return running
}

func (server *server) start() {
	server.t.Helper()
	server.process, server.output = command(server.t, server.settings)
	if err := server.process.Start(); err != nil {
		server.t.Fatal(err)
	}
	transport := &http.Transport{}
	transportCredentials := insecure.NewCredentials()
	if server.roots != nil {
		transport.TLSClientConfig = &tls.Config{RootCAs: server.roots}
		transportCredentials = credentials.NewTLS(&tls.Config{RootCAs: server.roots})
	}
	server.client = &http.Client{Transport: transport, Timeout: waitLimit}
	connection, err := grpc.NewClient(server.settings["DATASNOOP_GRPC_ADDRESS"], grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		server.t.Fatal(err)
	}
	server.telemetry = connection
	waitFor(server.t, "readiness", func() bool {
		response, err := server.client.Get(server.address("/health/ready"))
		if err != nil {
			return false
		}
		defer response.Body.Close()
		return response.StatusCode == http.StatusOK
	})
}

// stop ends the server with SIGTERM and requires a clean exit.
func (server *server) stop() {
	server.t.Helper()
	if server.process == nil {
		return
	}
	process := server.process
	server.process = nil
	_ = server.telemetry.Close()
	server.client.CloseIdleConnections()
	if err := process.Process.Signal(syscall.SIGTERM); err != nil {
		server.t.Errorf("stop server: %v", err)
	}
	kill := time.AfterFunc(waitLimit, func() { _ = process.Process.Kill() })
	defer kill.Stop()
	if err := process.Wait(); err != nil {
		server.t.Errorf("server exit: %v", err)
	}
	output := server.output.String()
	for _, secret := range []string{ingestionToken, queryToken} {
		if strings.Contains(output, secret) {
			server.t.Errorf("server output contains a token")
		}
	}
	if server.t.Failed() {
		server.t.Logf("server output:\n%s", output)
	}
}

func (server *server) restart() {
	server.t.Helper()
	server.stop()
	server.start()
}

func (server *server) address(path string) string {
	scheme := "http://"
	if server.roots != nil {
		scheme = "https://"
	}
	return scheme + server.settings["DATASNOOP_HTTP_ADDRESS"] + path
}

func (server *server) request(method, path, authorization, body string) (int, string) {
	server.t.Helper()
	request, err := http.NewRequest(method, server.address(path), strings.NewReader(body))
	if err != nil {
		server.t.Fatal(err)
	}
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response, err := server.client.Do(request)
	if err != nil {
		server.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		server.t.Fatal(err)
	}
	return response.StatusCode, string(content)
}

func graphqlBody(t *testing.T, query string, variables map[string]any) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// queryErrors returns the response data and the raw GraphQL errors.
func (server *server) queryErrors(query string, variables map[string]any) (json.RawMessage, string) {
	server.t.Helper()
	status, body := server.request(http.MethodPost, "/graphql", "Bearer "+queryToken, graphqlBody(server.t, query, variables))
	if status != http.StatusOK {
		server.t.Fatalf("query status = %d, body = %s", status, body)
	}
	var response struct{ Data, Errors json.RawMessage }
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		server.t.Fatal(err)
	}
	return response.Data, string(response.Errors)
}

func (server *server) query(result any, query string, variables map[string]any) {
	server.t.Helper()
	data, failures := server.queryErrors(query, variables)
	if failures != "" {
		server.t.Fatalf("query errors = %s", failures)
	}
	if err := json.Unmarshal(data, result); err != nil {
		server.t.Fatalf("decode %s: %v", data, err)
	}
}

func withToken(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "x-datasnoop-token", token)
}

func waitFor(t *testing.T, condition string, met func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitLimit); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if met() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", condition)
}
