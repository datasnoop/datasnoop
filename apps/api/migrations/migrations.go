// Package migrations embeds the database schema shipped with the server.
package migrations

import "embed"

// Files contains the migrations that create and extend the schema.
//
//go:embed *.up.sql
var Files embed.FS
