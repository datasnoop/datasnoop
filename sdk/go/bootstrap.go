package datasnoop

import (
	"context"
	"crypto/tls"
	"errors"
	"net/url"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	ServiceName string
	Endpoint    string
	Token       string
}

type Client struct{ provider *sdktrace.TracerProvider }

func Bootstrap(ctx context.Context, config Config) (*Client, error) {
	endpoint, err := validateConfig(config)
	if err != nil {
		return nil, err
	}
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(endpoint.Host), otlptracegrpc.WithTLSCredentials(transportCredentials(endpoint)), otlptracegrpc.WithHeaders(map[string]string{"x-datasnoop-token": config.Token}))
	if err != nil {
		return nil, fmtError("create telemetry exporter", err)
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(resource.NewWithAttributes("", semconv.ServiceName(config.ServiceName))))
	otel.SetTracerProvider(provider)
	return &Client{provider: provider}, nil
}

func (client *Client) Shutdown(ctx context.Context) error {
	if client == nil || client.provider == nil {
		return nil
	}
	return client.provider.Shutdown(ctx)
}

// transportCredentials is always passed to the exporter, because explicit
// credentials override any OTEL_EXPORTER_OTLP_* transport setting in the environment.
func transportCredentials(endpoint *url.URL) credentials.TransportCredentials {
	if endpoint.Scheme == "http" {
		return insecure.NewCredentials()
	}
	return credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
}

func validateConfig(config Config) (*url.URL, error) {
	if strings.TrimSpace(config.ServiceName) == "" {
		return nil, errors.New("DataSnoop service name is required")
	}
	if strings.TrimSpace(config.Token) == "" {
		return nil, errors.New("DataSnoop credential is required")
	}
	parsed, err := url.Parse(config.Endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("DataSnoop endpoint must be an absolute http or https URL")
	}
	return parsed, nil
}

func fmtError(prefix string, err error) error { return errors.New(prefix + ": " + err.Error()) }
