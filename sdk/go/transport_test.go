package datasnoop_test

import (
	"bytes"
	"context"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/sdk/go"
	"go.opentelemetry.io/otel"
	logsv1 "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	metricsv1 "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	tracev1 "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

const (
	transportToken       = "transport-test-credential"
	transportRoute       = "/transport-test-route"
	tlsHandshakeRecord   = 0x16
	http2ConnectionStart = "PRI * HTTP/2.0"
)

func TestHTTPEndpointExportsWithoutTLS(t *testing.T) {
	clearExporterEnvironment(t)
	receiver := startReceiver(t)

	if err := exportOneOperation(t, "http://"+receiver.address, 5*time.Second); err != nil {
		t.Fatalf("export to plaintext endpoint: %v", err)
	}
	receiver.requireDelivery(t)
	receiver.requirePlaintext(t)
}

func TestHTTPEndpointIgnoresAmbientTLSConfiguration(t *testing.T) {
	clearExporterEnvironment(t)
	certificate := filepath.Join(t.TempDir(), "ca.pem")
	encoded := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: untrustedServer(t).Certificate().Raw})
	if err := os.WriteFile(certificate, encoded, 0o600); err != nil {
		t.Fatalf("write certificate: %v", err)
	}
	t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", certificate)
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "false")
	receiver := startReceiver(t)

	if err := exportOneOperation(t, "http://"+receiver.address, 5*time.Second); err != nil {
		t.Fatalf("export to plaintext endpoint: %v", err)
	}
	receiver.requireDelivery(t)
	receiver.requirePlaintext(t)
}

// The receiver only speaks plaintext, so it never completes the TLS handshake.
func TestHTTPSEndpointNeverFallsBackToPlaintext(t *testing.T) {
	clearExporterEnvironment(t)
	receiver := startReceiver(t)

	if err := exportOneOperation(t, "https://"+receiver.address, 2*time.Second); err == nil {
		t.Fatal("export succeeded against a server without TLS support")
	}
	receiver.requireOnlyTLS(t)
}

func TestHTTPSEndpointIgnoresAmbientInsecureConfiguration(t *testing.T) {
	clearExporterEnvironment(t)
	receiver := startReceiver(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://"+receiver.address)
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_INSECURE", "true")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_INSECURE", "true")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_INSECURE", "true")

	if err := exportOneOperation(t, "https://"+receiver.address, 2*time.Second); err == nil {
		t.Fatal("export succeeded against a server without TLS support")
	}
	receiver.requireOnlyTLS(t)
}

func TestHTTPSEndpointRejectsUntrustedCertificate(t *testing.T) {
	clearExporterEnvironment(t)
	certificate := untrustedServer(t).TLS.Certificates[0]
	receiver := startReceiver(t, grpc.Creds(credentials.NewServerTLSFromCert(&certificate)))

	if err := exportOneOperation(t, "https://"+receiver.address, 2*time.Second); err == nil {
		t.Fatal("export succeeded with an untrusted certificate")
	}
	receiver.requireOnlyTLS(t)
}

func clearExporterEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{"ENDPOINT", "INSECURE", "CERTIFICATE", "CLIENT_CERTIFICATE", "CLIENT_KEY"} {
		t.Setenv("OTEL_EXPORTER_OTLP_"+name, "")
		t.Setenv("OTEL_EXPORTER_OTLP_TRACES_"+name, "")
		t.Setenv("OTEL_EXPORTER_OTLP_LOGS_"+name, "")
		t.Setenv("OTEL_EXPORTER_OTLP_METRICS_"+name, "")
	}
}

// untrustedServer supplies a certificate for 127.0.0.1 that no system trusts.
func untrustedServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	return server
}

func exportOneOperation(t *testing.T, endpoint string, timeout time.Duration) error {
	t.Helper()
	previous := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	client, err := datasnoop.Bootstrap(context.Background(), datasnoop.Config{ServiceName: "checkout", Endpoint: endpoint, Token: transportToken})
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	handler := datasnoop.HTTP(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusOK) }), func(*http.Request) string { return transportRoute })
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, transportRoute, nil))
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return client.Shutdown(ctx)
}

type traceReceiver struct {
	tracev1.UnimplementedTraceServiceServer
	address  string
	listener *recordingListener
	mutex    sync.Mutex
	tokens   []string
}

func startReceiver(t *testing.T, options ...grpc.ServerOption) *traceReceiver {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	receiver := &traceReceiver{address: listener.Addr().String(), listener: &recordingListener{Listener: listener}}
	server := grpc.NewServer(options...)
	tracev1.RegisterTraceServiceServer(server, receiver)
	logsv1.RegisterLogsServiceServer(server, &logsv1.UnimplementedLogsServiceServer{})
	metricsv1.RegisterMetricsServiceServer(server, &acceptingMetrics{})
	go server.Serve(receiver.listener)
	t.Cleanup(server.Stop)
	return receiver
}

func (receiver *traceReceiver) Export(ctx context.Context, _ *tracev1.ExportTraceServiceRequest) (*tracev1.ExportTraceServiceResponse, error) {
	incoming, _ := metadata.FromIncomingContext(ctx)
	receiver.mutex.Lock()
	defer receiver.mutex.Unlock()
	receiver.tokens = append(receiver.tokens, incoming.Get("x-datasnoop-token")...)
	return &tracev1.ExportTraceServiceResponse{}, nil
}

type acceptingMetrics struct {
	metricsv1.UnimplementedMetricsServiceServer
}

func (*acceptingMetrics) Export(context.Context, *metricsv1.ExportMetricsServiceRequest) (*metricsv1.ExportMetricsServiceResponse, error) {
	return &metricsv1.ExportMetricsServiceResponse{}, nil
}

func (receiver *traceReceiver) deliveredTokens() []string {
	receiver.mutex.Lock()
	defer receiver.mutex.Unlock()
	return append([]string(nil), receiver.tokens...)
}

func (receiver *traceReceiver) requireDelivery(t *testing.T) {
	t.Helper()
	if tokens := receiver.deliveredTokens(); len(tokens) != 1 || tokens[0] != transportToken {
		t.Fatalf("delivered credentials = %q, want one %q", tokens, transportToken)
	}
}

func (receiver *traceReceiver) requirePlaintext(t *testing.T) {
	t.Helper()
	connections := receiver.listener.received()
	if len(connections) == 0 {
		t.Fatal("SDK sent nothing to the endpoint")
	}
	for _, sent := range connections {
		if !bytes.HasPrefix(sent, []byte(http2ConnectionStart)) {
			t.Fatalf("connection starts with %q, want the HTTP/2 preface", sent[:min(len(sent), 16)])
		}
	}
}

func (receiver *traceReceiver) requireOnlyTLS(t *testing.T) {
	t.Helper()
	connections := receiver.listener.received()
	if len(connections) == 0 {
		t.Fatal("SDK sent nothing to the endpoint")
	}
	for _, sent := range connections {
		if sent[0] != tlsHandshakeRecord {
			t.Fatalf("connection starts with %q, want a TLS handshake record", sent[:min(len(sent), 16)])
		}
		if bytes.Contains(sent, []byte(transportToken)) || bytes.Contains(sent, []byte(transportRoute)) {
			t.Fatal("credential or telemetry was sent in plaintext")
		}
	}
	if tokens := receiver.deliveredTokens(); len(tokens) != 0 {
		t.Fatalf("receiver accepted %d exports, want none", len(tokens))
	}
}

// recordingListener keeps the bytes that clients send on each connection.
type recordingListener struct {
	net.Listener
	mutex       sync.Mutex
	connections []*recordingConnection
}

func (listener *recordingListener) Accept() (net.Conn, error) {
	connection, err := listener.Listener.Accept()
	if err != nil {
		return nil, err
	}
	recorded := &recordingConnection{Conn: connection}
	listener.mutex.Lock()
	defer listener.mutex.Unlock()
	listener.connections = append(listener.connections, recorded)
	return recorded, nil
}

// received omits connections on which no byte has arrived yet.
func (listener *recordingListener) received() [][]byte {
	listener.mutex.Lock()
	defer listener.mutex.Unlock()
	result := make([][]byte, 0, len(listener.connections))
	for _, connection := range listener.connections {
		if sent := connection.received(); len(sent) > 0 {
			result = append(result, sent)
		}
	}
	return result
}

type recordingConnection struct {
	net.Conn
	mutex sync.Mutex
	sent  []byte
}

func (connection *recordingConnection) Read(buffer []byte) (int, error) {
	count, err := connection.Conn.Read(buffer)
	connection.mutex.Lock()
	defer connection.mutex.Unlock()
	connection.sent = append(connection.sent, buffer[:count]...)
	return count, err
}

func (connection *recordingConnection) received() []byte {
	connection.mutex.Lock()
	defer connection.mutex.Unlock()
	return append([]byte(nil), connection.sent...)
}
