// Command seed fills a local database with a demo user (demo@example.com /
// demo12345) and about six months of sample data.
//
//	go run ./cmd/seed          # does nothing if the demo user already exists
//	go run ./cmd/seed --reset  # rebuilds the demo user's data
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"finans-app-backend/infrastructure/config"
	"finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/demo"
	"finans-app-backend/internal/secrets"

	"github.com/jackc/pgx/v5"
)

func main() {
	reset := flag.Bool("reset", false, "demo kullanıcısının verisini silip yeniden oluştur")
	allowRemote := flag.Bool("allow-remote", false, "yerel olmayan bir veritabanına yazmaya izin ver")
	flag.Parse()
	config.LoadDotEnv(".env")

	if os.Getenv("APP_ENV") == "production" {
		log.Fatal("seed: APP_ENV=production iken demo verisi yüklenmez")
	}

	// Bilinen parolalı kullanıcı ve örnek fiyatlar uzak bir veritabanına
	// yanlışlıkla yazılmasın (.env'deki APP_ENV genelde development'tır).
	conn, err := pgx.ParseConfig(os.Getenv("DATABASE_POOL_URL"))
	if err != nil {
		log.Fatalf("seed: DATABASE_POOL_URL okunamadı: %v", err)
	}
	if !*allowRemote && !isLocalHost(conn.Host) {
		log.Fatalf("seed: %s yerel bir veritabanı değil; bilerek yapıyorsan --allow-remote ekle", conn.Host)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pool, err := db.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("seed: veritabanı bağlantı hatası: %v", err)
	}
	defer pool.Close()

	opt := demo.Options{
		Today: time.Now(), Reset: *reset,
		ClaudeKey: realKey("DEMO_CLAUDE_API_KEY"), GeminiKey: realKey("DEMO_GEMINI_API_KEY"),
	}
	if opt.ClaudeKey != "" || opt.GeminiKey != "" {
		if opt.Box, err = secrets.FromEnv(); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}
	created, err := demo.Run(ctx, pool, opt)
	switch {
	case err != nil:
		log.Fatalf("seed: %v", err)
	case created:
		log.Printf("seed: demo verisi hazır (%s / %s)", demo.Email, demo.Password)
	default:
		log.Print("seed: demo kullanıcısı zaten var, değişiklik yapılmadı (yenilemek için --reset)")
	}
}

// realKey treats the .env.example placeholder as unset.
func realKey(name string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "change-me" {
		return ""
	}
	return v
}

// isLocalHost accepts loopback, unix sockets and single-label names such as
// the compose service "db".
func isLocalHost(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return strings.HasPrefix(host, "/") || !strings.Contains(host, ".")
}
