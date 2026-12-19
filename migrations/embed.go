package migrations

import "embed"

//go:embed 000001_initial.up.sql
var Files embed.FS
