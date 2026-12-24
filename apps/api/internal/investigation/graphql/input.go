package graphql

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/investigation"
	graphql "github.com/graphql-go/graphql"
)

const maxPageSize = 100

// withSelection adds the arguments that every telemetry query requires.
func withSelection(arguments graphql.FieldConfigArgument) graphql.FieldConfigArgument {
	result := graphql.FieldConfigArgument{
		"service":     {Type: graphql.NewNonNull(graphql.String)},
		"environment": {Type: graphql.NewNonNull(graphql.String), Description: "Telemetry without an environment belongs to \"default\"."},
		"from":        {Type: graphql.NewNonNull(graphql.String), Description: "Start of the time window in RFC 3339 format, inclusive."},
		"to":          {Type: graphql.NewNonNull(graphql.String), Description: "End of the time window in RFC 3339 format, exclusive."},
	}
	maps.Copy(result, arguments)
	return result
}

// withPage adds the arguments of a paginated list.
func withPage(arguments graphql.FieldConfigArgument) graphql.FieldConfigArgument {
	result := graphql.FieldConfigArgument{
		"first": {Type: graphql.Int, Description: "Page size from 1 to 100. The default is 100."},
		"after": {Type: graphql.String, Description: "The nextCursor of the previous page."},
	}
	maps.Copy(result, arguments)
	return result
}

func parseSelection(arguments map[string]any) (investigation.Selection, error) {
	service, err := parseText(arguments, "service")
	if err != nil {
		return investigation.Selection{}, err
	}
	environment, err := parseText(arguments, "environment")
	if err != nil {
		return investigation.Selection{}, err
	}
	from, err := parseTime(arguments, "from")
	if err != nil {
		return investigation.Selection{}, err
	}
	to, err := parseTime(arguments, "to")
	if err != nil {
		return investigation.Selection{}, err
	}
	if !to.After(from) {
		return investigation.Selection{}, errors.New("to must be after from")
	}
	return investigation.Selection{Service: service, Environment: environment, From: from, To: to}, nil
}

func parsePage(arguments map[string]any) (investigation.Page, error) {
	page := investigation.Page{Limit: maxPageSize}
	if first, ok := arguments["first"].(int); ok {
		if first < 1 || first > maxPageSize {
			return page, fmt.Errorf("first must be between 1 and %d", maxPageSize)
		}
		page.Limit = first
	}
	if after, ok := arguments["after"].(string); ok {
		// Unsigned parsing rejects signs; 31 bits leave room for adding a page.
		offset, err := strconv.ParseUint(after, 10, 31)
		if err != nil {
			return page, errors.New("after must be a nextCursor value from a previous page")
		}
		page.Offset = int(offset)
	}
	return page, nil
}

func parseTime(arguments map[string]any, name string) (time.Time, error) {
	value, _ := arguments[name].(string)
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be an RFC 3339 time such as 2026-01-31T12:00:00Z", name)
	}
	return parsed, nil
}

// parseText returns an empty string for an omitted argument.
func parseText(arguments map[string]any, name string) (string, error) {
	value, _ := arguments[name].(string)
	if strings.ContainsRune(value, 0) {
		return "", fmt.Errorf("%s must not contain a NUL character", name)
	}
	return value, nil
}

// peek asks for one item more than the page holds, which tells cut whether
// another page follows.
func peek(page investigation.Page) investigation.Page {
	return investigation.Page{Limit: page.Limit + 1, Offset: page.Offset}
}

// cut returns the items of the page and its next cursor, which is nil on the
// last page.
func cut[Item any](items []Item, page investigation.Page) ([]Item, any) {
	if len(items) <= page.Limit {
		return items, nil
	}
	return items[:page.Limit], strconv.Itoa(page.Offset + page.Limit)
}

func pageOf[Item any](items []Item, page investigation.Page, convert func(Item) map[string]any) map[string]any {
	items, next := cut(items, page)
	converted := make([]map[string]any, len(items))
	for index, item := range items {
		converted[index] = convert(item)
	}
	return map[string]any{"items": converted, "nextCursor": next}
}

// unavailable logs a storage failure and hides its details from the client.
func unavailable(ctx context.Context, err error) error {
	if ctx.Err() == nil {
		slog.ErrorContext(ctx, "investigation query failed", "error", err)
	}
	return errors.New("investigation data is temporarily unavailable")
}
