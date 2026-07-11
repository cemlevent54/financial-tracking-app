package dependencies

// Dependencies, uygulama genelinde paylaşılan bağımlılıkları (db pool, config, vb.)
// bir arada tutar ve modüllere enjekte edilir (SPEC §3.1).
type Dependencies struct {
	// DB   *pgxpool.Pool
	// Cfg  config.Config
}
