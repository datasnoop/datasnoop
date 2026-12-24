//go:build e2e

package e2e

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type diagnosticsResult struct {
	PlatformDiagnostics struct {
		RestartID                              string
		Accepted, Rejected, Throttled, Dropped int
	}
}

func (server *server) diagnostics() diagnosticsResult {
	server.t.Helper()
	var result diagnosticsResult
	server.query(&result, `{ platformDiagnostics { restartId accepted rejected throttled dropped } }`, nil)
	return result
}

func TestUnstorableTextIsRejectedAndCounted(t *testing.T) {
	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, nil, nil)
	at := time.Now().UTC()
	server.sendSpans("", span(1, "/orders", 500, at, time.Second))
	rejected, err := server.sendLogs(logRecord(1, "stored", "ERROR", at), logRecord(1, "not\x00stored", "ERROR", at))
	if err != nil || rejected != 1 {
		t.Fatalf("mixed request: rejected = %d, err = %v", rejected, err)
	}
	if got := messages(server.open(1, at, nil)); len(got) != 1 || got[0] != "stored" {
		t.Errorf("stored logs = %v", got)
	}
	if _, err := server.sendLogs(logRecord(1, "message", "ERROR\x00", at)); status.Code(err) != codes.InvalidArgument {
		t.Errorf("wholly unstorable request: %v", err)
	}

	before := server.diagnostics().PlatformDiagnostics
	if before.RestartID == "" || before.Accepted != 2 || before.Rejected != 2 {
		t.Errorf("diagnostics = %+v", before)
	}
	server.restart()
	after := server.diagnostics().PlatformDiagnostics
	if after.RestartID == "" || after.RestartID == before.RestartID || after.Accepted != 0 || after.Rejected != 0 {
		t.Errorf("diagnostics after restart = %+v, before = %+v", after, before)
	}
}

func completedCycles(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM retention_cycles WHERE status = 'completed'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestRestartKeepsRecentTelemetryAndRemovesExpired(t *testing.T) {
	databaseURL, pool := newDatabase(t)
	server := startServer(t, databaseURL, map[string]string{"DATASNOOP_RETENTION_DAYS": "7"}, nil)
	if code, body := server.request(http.MethodGet, "/retention", "Bearer "+queryToken, ""); code != http.StatusOK || !strings.Contains(body, "168h0m0s") {
		t.Errorf("retention policy: status = %d, body = %s", code, body)
	}
	waitFor(t, "the first retention cycle", func() bool { return completedCycles(t, pool) == 1 })

	recent, expired := time.Now().UTC(), time.Now().UTC().AddDate(-1, 0, 0)
	server.sendSpans("", span(1, "/orders", 500, recent, time.Second), span(2, "/orders", 500, expired, time.Second))
	requests := func(at time.Time) int {
		var result endpointsResult
		server.query(&result, endpointsQuery, around(at, nil))
		total := 0
		for _, item := range result.Endpoints.Items {
			total += item.Requests
		}
		return total
	}
	if requests(recent) != 1 || requests(expired) != 1 {
		t.Fatalf("before restart: recent = %d, expired = %d; want 1 and 1", requests(recent), requests(expired))
	}

	server.restart()
	waitFor(t, "the retention cycle after the restart", func() bool { return completedCycles(t, pool) == 2 })
	if requests(recent) != 1 || requests(expired) != 0 {
		t.Errorf("after restart: recent = %d, expired = %d; want 1 and 0", requests(recent), requests(expired))
	}
}

func TestServerRefusesInvalidConfiguration(t *testing.T) {
	for name, test := range map[string]struct{ query, address, mention string }{
		"missing query token":        {"", "127.0.0.1:0", "DATASNOOP_QUERY_TOKEN"},
		"same tokens":                {ingestionToken, "127.0.0.1:0", "different values"},
		"exposed without encryption": {queryToken, "0.0.0.0:0", "DATASNOOP_ALLOW_PLAINTEXT"},
	} {
		t.Run(name, func(t *testing.T) {
			process, output := command(t, map[string]string{
				"DATASNOOP_DATABASE_URL": "postgres://127.0.0.1:1/none", "DATASNOOP_INGESTION_TOKEN": ingestionToken,
				"DATASNOOP_QUERY_TOKEN": test.query, "DATASNOOP_HTTP_ADDRESS": test.address,
			})
			if err := process.Run(); err == nil {
				t.Error("the server exited successfully")
			}
			if text := output.String(); !strings.Contains(text, test.mention) || strings.Contains(text, ingestionToken) {
				t.Errorf("output = %s", text)
			}
		})
	}
}

func TestCertificateSecuresBothPorts(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, IsCA: true, BasicConstraintsValid: true}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	encodedKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	certFile, keyFile := filepath.Join(directory, "cert.pem"), filepath.Join(directory, "key.pem")
	encodedCertificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate})
	if err := os.WriteFile(certFile, encodedCertificate, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encodedKey}), 0o600); err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(encodedCertificate)

	databaseURL, _ := newDatabase(t)
	server := startServer(t, databaseURL, map[string]string{"DATASNOOP_TLS_CERT_FILE": certFile, "DATASNOOP_TLS_KEY_FILE": keyFile}, roots)
	at := time.Now().UTC()
	server.sendSpans("", span(1, "/orders", 500, at, time.Second))
	if item := server.open(1, at, nil).Occurrence; item.Status != 500 {
		t.Errorf("occurrence = %+v", item)
	}
	response, err := http.Get("http://" + server.settings["DATASNOOP_HTTP_ADDRESS"] + "/health/live")
	if err == nil {
		defer response.Body.Close()
		if response.StatusCode == http.StatusOK {
			t.Error("plaintext queries are served beside TLS")
		}
	}
}
