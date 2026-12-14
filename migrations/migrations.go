// Package migrations embeds SQL migration files so both the migrate
// command and integration tests can apply them without filesystem access.
package migrations

import "embed"

// FS contains all *.sql migration files.
//
//go:embed *.sql
var FS embed.FS
