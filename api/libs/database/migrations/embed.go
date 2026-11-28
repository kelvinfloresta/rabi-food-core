// Package migrations holds the schema migrations, embedded so the migrate binary carries them.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
