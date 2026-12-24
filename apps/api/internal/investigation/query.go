// Package investigation owns historical incident query use cases.
package investigation

import (
	"context"
	"time"
)

type EndpointSummary struct {
	Route            string
	Requests, Errors int64
	AverageDuration  time.Duration
}
type EndpointReader interface {
	Endpoints(context.Context, string, string, time.Time, time.Time) ([]EndpointSummary, error)
}

// HostContextWindow is how far host context reaches before and after the start
// of an occurrence.
const HostContextWindow = 5 * time.Minute

// Selection limits a query to one service, environment and time window. From is
// inclusive and To is exclusive.
type Selection struct {
	Service, Environment string
	From, To             time.Time
}

// Page selects part of an ordered result. A zero Limit means no limit.
type Page struct{ Limit, Offset int }

type Occurrence struct {
	TraceID, SpanID, ParentSpanID string
	Route, Method                 string
	StatusCode                    int
	StartedAt                     time.Time
	Duration                      time.Duration
	// HostID is empty when the operation did not identify its host.
	HostID, HostName string
	Attributes       map[string]string
}

type LogEntry struct {
	Timestamp         time.Time
	Severity, Message string
	TraceID, SpanID   string
	Attributes        map[string]string
}

// Host context states.
const (
	HostContextAvailable = "available"
	// HostContextStale means that only measurements older than the window exist.
	HostContextStale   = "stale"
	HostContextMissing = "missing"
)

type HostContext struct {
	HostID, HostName  string
	Name, Unit, State string
	Value             float64
	Timestamp         time.Time
	Attributes        map[string]string
}
