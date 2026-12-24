package config_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/platform/config"
)

const (
	ingestionSecret = "ingestion-secret-value"
	querySecret     = "query-secret-value"
	databaseSecret  = "database-secret-value"
)

func load(overrides map[string]string) (config.Config, error) {
	values := map[string]string{
		config.DatabaseURL:    "postgres://datasnoop:" + databaseSecret + "@127.0.0.1:5432/datasnoop",
		config.IngestionToken: ingestionSecret,
		config.QueryToken:     querySecret,
	}
	for name, value := range overrides {
		values[name] = value
	}
	return config.Load(func(name string) string { return values[name] })
}

func writeCertificate(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour)}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	encodedKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	certFile, keyFile = filepath.Join(directory, "cert.pem"), filepath.Join(directory, "key.pem")
	for path, block := range map[string]*pem.Block{
		certFile: {Type: "CERTIFICATE", Bytes: certificate},
		keyFile:  {Type: "PRIVATE KEY", Bytes: encodedKey},
	} {
		if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return certFile, keyFile
}

func TestLoadUsesLocalOnlyDefaults(t *testing.T) {
	loaded, err := load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.GRPCAddress != "127.0.0.1:4317" || loaded.HTTPAddress != "127.0.0.1:8080" {
		t.Errorf("default addresses are %s and %s", loaded.GRPCAddress, loaded.HTTPAddress)
	}
	if loaded.TLS != nil || loaded.Retention.Duration != 30*24*time.Hour {
		t.Errorf("unexpected TLS or retention default: %v, %v", loaded.TLS, loaded.Retention.Duration)
	}
}

func TestLoadAcceptsSupportedValues(t *testing.T) {
	certFile, keyFile := writeCertificate(t)
	for name, overrides := range map[string]map[string]string{
		"localhost name":           {config.HTTPAddress: "localhost:9000"},
		"IPv6 loopback":            {config.GRPCAddress: "[::1]:4317"},
		"exposed with plaintext":   {config.HTTPAddress: "0.0.0.0:8080", config.GRPCAddress: ":4317", config.AllowPlaintext: "true"},
		"exposed with TLS":         {config.HTTPAddress: "0.0.0.0:8080", config.TLSCertFile: certFile, config.TLSKeyFile: keyFile},
		"shortest retention":       {config.RetentionDays: "1"},
		"longest retention":        {config.RetentionDays: "365"},
		"plaintext off on default": {config.AllowPlaintext: "false"},
	} {
		t.Run(name, func(t *testing.T) {
			loaded, err := load(overrides)
			if err != nil {
				t.Fatal(err)
			}
			if (loaded.TLS != nil) != (overrides[config.TLSCertFile] != "") {
				t.Errorf("TLS configured: %t", loaded.TLS != nil)
			}
		})
	}
}

func TestLoadRefusesInvalidConfiguration(t *testing.T) {
	certFile, _ := writeCertificate(t)
	_, otherKeyFile := writeCertificate(t)
	exposedWithout := []string{config.TLSCertFile, config.TLSKeyFile, config.AllowPlaintext}
	for name, test := range map[string]struct {
		overrides map[string]string
		mentions  []string
	}{
		"missing database URL":       {map[string]string{config.DatabaseURL: ""}, []string{config.DatabaseURL}},
		"malformed database URL":     {map[string]string{config.DatabaseURL: "postgres://user:" + databaseSecret + "@host:port/%zz"}, []string{config.DatabaseURL}},
		"missing ingestion token":    {map[string]string{config.IngestionToken: ""}, []string{config.IngestionToken}},
		"missing query token":        {map[string]string{config.QueryToken: ""}, []string{config.QueryToken}},
		"blank query token":          {map[string]string{config.QueryToken: "  "}, []string{config.QueryToken}},
		"token with line break":      {map[string]string{config.QueryToken: querySecret + "\n"}, []string{config.QueryToken}},
		"token outside ASCII":        {map[string]string{config.IngestionToken: ingestionSecret + "é"}, []string{config.IngestionToken}},
		"same tokens":                {map[string]string{config.QueryToken: ingestionSecret}, []string{config.IngestionToken, config.QueryToken, "different"}},
		"exposed gRPC address":       {map[string]string{config.GRPCAddress: "0.0.0.0:4317"}, append([]string{config.GRPCAddress}, exposedWithout...)},
		"exposed HTTP address":       {map[string]string{config.HTTPAddress: "192.0.2.1:8080"}, append([]string{config.HTTPAddress}, exposedWithout...)},
		"address without host":       {map[string]string{config.HTTPAddress: ":8080"}, append([]string{config.HTTPAddress}, exposedWithout...)},
		"address by host name":       {map[string]string{config.HTTPAddress: "example.test:8080"}, append([]string{config.HTTPAddress}, exposedWithout...)},
		"plaintext explicitly off":   {map[string]string{config.HTTPAddress: ":8080", config.AllowPlaintext: "false"}, append([]string{config.HTTPAddress}, exposedWithout...)},
		"address without port":       {map[string]string{config.HTTPAddress: "127.0.0.1"}, []string{config.HTTPAddress}},
		"address with invalid port":  {map[string]string{config.HTTPAddress: "127.0.0.1:70000"}, []string{config.HTTPAddress}},
		"certificate without key":    {map[string]string{config.TLSCertFile: certFile}, []string{config.TLSCertFile, config.TLSKeyFile}},
		"key without certificate":    {map[string]string{config.TLSKeyFile: otherKeyFile}, []string{config.TLSCertFile, config.TLSKeyFile}},
		"mismatched certificate":     {map[string]string{config.TLSCertFile: certFile, config.TLSKeyFile: otherKeyFile}, []string{config.TLSCertFile, config.TLSKeyFile}},
		"unreadable certificate":     {map[string]string{config.TLSCertFile: "missing.pem", config.TLSKeyFile: otherKeyFile}, []string{config.TLSCertFile, "missing.pem"}},
		"ambiguous plaintext choice": {map[string]string{config.AllowPlaintext: "maybe"}, []string{config.AllowPlaintext}},
		"retention below range":      {map[string]string{config.RetentionDays: "0"}, []string{config.RetentionDays, "1 and 365 days"}},
		"retention above range":      {map[string]string{config.RetentionDays: "366"}, []string{config.RetentionDays, "1 and 365 days"}},
		"retention overflow":         {map[string]string{config.RetentionDays: "9999999999999"}, []string{config.RetentionDays, "1 and 365"}},
		"retention not a number":     {map[string]string{config.RetentionDays: "30d"}, []string{config.RetentionDays, "1 and 365"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := load(test.overrides)
			if err == nil {
				t.Fatal("expected the configuration to be refused")
			}
			for _, mention := range test.mentions {
				if !strings.Contains(err.Error(), mention) {
					t.Errorf("error does not mention %q: %v", mention, err)
				}
			}
			requireNoSecrets(t, err)
		})
	}
}

func TestLoadReportsEveryProblemTogether(t *testing.T) {
	_, err := load(map[string]string{config.QueryToken: "", config.RetentionDays: "0", config.HTTPAddress: ":8080"})
	if err == nil {
		t.Fatal("expected the configuration to be refused")
	}
	for _, name := range []string{config.QueryToken, config.RetentionDays, config.HTTPAddress} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
	requireNoSecrets(t, err)
}

func requireNoSecrets(t *testing.T, err error) {
	t.Helper()
	for _, secret := range []string{ingestionSecret, querySecret, databaseSecret} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error contains a secret: %v", err)
		}
	}
}
