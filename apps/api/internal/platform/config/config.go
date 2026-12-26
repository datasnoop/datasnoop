// Package config reads and validates the server configuration.
package config

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/platform/retention"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Environment variables that configure the server.
const (
	DatabaseURL    = "DATASNOOP_DATABASE_URL"
	IngestionToken = "DATASNOOP_INGESTION_TOKEN"
	QueryToken     = "DATASNOOP_QUERY_TOKEN"
	GRPCAddress    = "DATASNOOP_GRPC_ADDRESS"
	HTTPAddress    = "DATASNOOP_HTTP_ADDRESS"
	TLSCertFile    = "DATASNOOP_TLS_CERT_FILE"
	TLSKeyFile     = "DATASNOOP_TLS_KEY_FILE"
	AllowPlaintext = "DATASNOOP_ALLOW_PLAINTEXT"
	RetentionDays  = "DATASNOOP_RETENTION_DAYS"
)

const (
	defaultGRPCAddress = "127.0.0.1:4317"
	defaultHTTPAddress = "127.0.0.1:8080"
)

// Config is a validated server configuration.
type Config struct {
	DatabaseURL    string
	IngestionToken string
	QueryToken     string
	GRPCAddress    string
	HTTPAddress    string
	// TLS secures both listeners. It is nil when the server uses plaintext.
	TLS       *tls.Config
	Retention retention.Policy
}

// Load validates the configuration returned by getenv, usually os.Getenv. The
// error lists every problem by variable name and never contains the value of a
// secret.
func Load(getenv func(string) string) (Config, error) {
	config := Config{
		DatabaseURL:    getenv(DatabaseURL),
		IngestionToken: getenv(IngestionToken),
		QueryToken:     getenv(QueryToken),
		GRPCAddress:    valueOr(getenv(GRPCAddress), defaultGRPCAddress),
		HTTPAddress:    valueOr(getenv(HTTPAddress), defaultHTTPAddress),
	}
	var problems []error
	report := func(err error) {
		if err != nil {
			problems = append(problems, err)
		}
	}

	report(validateDatabaseURL(config.DatabaseURL))
	report(validateToken(IngestionToken, config.IngestionToken))
	report(validateToken(QueryToken, config.QueryToken))
	if config.IngestionToken != "" && config.IngestionToken == config.QueryToken {
		report(fmt.Errorf("%s and %s must have different values", IngestionToken, QueryToken))
	}

	certFile, keyFile := getenv(TLSCertFile), getenv(TLSKeyFile)
	tlsConfig, err := loadTLS(certFile, keyFile)
	report(err)
	config.TLS = tlsConfig
	allowPlaintext, err := parseBool(AllowPlaintext, getenv(AllowPlaintext))
	report(err)
	encrypted := certFile != "" || keyFile != ""
	report(validateAddress(GRPCAddress, config.GRPCAddress, encrypted || allowPlaintext))
	report(validateAddress(HTTPAddress, config.HTTPAddress, encrypted || allowPlaintext))

	config.Retention, err = parseRetention(getenv(RetentionDays))
	report(err)

	if len(problems) > 0 {
		return Config{}, errors.Join(problems...)
	}
	return config, nil
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func validateDatabaseURL(value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", DatabaseURL)
	}
	if _, err := pgxpool.ParseConfig(value); err != nil {
		// The parser error can repeat parts of the connection string.
		return fmt.Errorf("%s must be a valid PostgreSQL connection string", DatabaseURL)
	}
	return nil
}

// validateToken accepts only values that HTTP headers and gRPC metadata carry
// unchanged.
func validateToken(name, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", name)
	}
	for _, character := range value {
		if character <= ' ' || character > '~' {
			return fmt.Errorf("%s must contain only printable ASCII characters without spaces", name)
		}
	}
	return nil
}

func loadTLS(certFile, keyFile string) (*tls.Config, error) {
	if certFile == "" && keyFile == "" {
		return nil, nil
	}
	if certFile == "" || keyFile == "" {
		return nil, fmt.Errorf("%s and %s must be set together", TLSCertFile, TLSKeyFile)
	}
	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("%s and %s must name a readable, matching certificate and key: %w", TLSCertFile, TLSKeyFile, err)
	}
	return &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{certificate}}, nil
}

func parseBool(name, value string) (bool, error) {
	if value == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", name)
	}
	return parsed, nil
}

func validateAddress(name, address string, exposable bool) error {
	host, port, err := net.SplitHostPort(address)
	if err == nil {
		_, err = strconv.ParseUint(port, 10, 16)
	}
	if err != nil {
		return fmt.Errorf("%s must be a host and numeric port such as 127.0.0.1:8080", name)
	}
	if exposable || isLoopback(host) {
		return nil
	}
	return fmt.Errorf("%s is reachable from other machines without encryption: set %s and %s to use TLS, or set %s=true if a trusted proxy or private network protects the traffic", name, TLSCertFile, TLSKeyFile, AllowPlaintext)
}

// isLoopback treats every host name except localhost as reachable from other
// machines, because resolving a name says nothing about its future address.
func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.Unmap().IsLoopback()
}

func parseRetention(value string) (retention.Policy, error) {
	if value == "" {
		return retention.Policy{Duration: retention.Default}, nil
	}
	// Sixteen bits keep the multiplication below from overflowing.
	days, err := strconv.ParseInt(value, 10, 16)
	if err != nil {
		return retention.Policy{}, fmt.Errorf("%s must be a whole number of days between 1 and 365", RetentionDays)
	}
	policy, err := retention.Validate(time.Duration(days) * 24 * time.Hour)
	if err != nil {
		return retention.Policy{}, fmt.Errorf("%s is out of range: %w", RetentionDays, err)
	}
	return policy, nil
}
