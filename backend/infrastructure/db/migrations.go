package db

import "embed"

// MigrationsFS, migration SQL dosyalarını binary'ye gömer (SPEC §3.2.5b).
// cmd/migrate bunu iofs kaynağı olarak kullanır — ayrı `migrate` CLI kurulumu gerekmez.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS
