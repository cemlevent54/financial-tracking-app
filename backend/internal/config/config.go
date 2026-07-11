package config

// Config, ortam değişkenlerinden yüklenen uygulama ayarlarını tutar (SPEC §3.1).
type Config struct {
	Port            string
	DatabaseURL     string // migration (direct connection, 5432)
	DatabasePoolURL string // uygulama (pooler/Supavisor, 6543)
	JWTSecret       string
}
