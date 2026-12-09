// Package migrations holds the reviewed schema changes that cmd/migrate applies in name order.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
