package migrations

import "embed"

// Files embeds all SQL migration scripts for the Go migration runner.
//
//go:embed *.sql
var Files embed.FS
