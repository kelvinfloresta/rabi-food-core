// Package seeds holds the demo data, embedded so it can be loaded where the files are not available.
package seeds

import _ "embed"

//go:embed seed.sql
var SQL string
