package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

//go:embed auth/*.sql
var AuthFS embed.FS
