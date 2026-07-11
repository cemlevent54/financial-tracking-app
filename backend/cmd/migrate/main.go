package main

import (
	"bufio"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	appdb "finans-app-backend/infrastructure/db"
)

// Migration runner (SPEC §3.2.5b): migration dosyaları embed.FS ile gömülü,
// ayrı `migrate` CLI kurulumu gerekmez. DATABASE_URL (direct connection) kullanılır.
//
// Kullanım:
//   go run ./cmd/migrate up        # tüm bekleyen migration'ları uygular
//   go run ./cmd/migrate down      # son migration'ı geri alır (1 adım)
//   go run ./cmd/migrate version   # mevcut versiyon + dirty durumu
//   go run ./cmd/migrate force 1   # dirty durumu temizler (versiyona zorlar)
func main() {
	loadDotEnv(".env")

	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL boş — backend/.env dolu mu, doğru dizinden mi çalıştırıyorsun?")
	}

	src, err := iofs.New(appdb.MigrationsFS, "migrations")
	if err != nil {
		log.Fatalf("migration kaynağı okunamadı: %v", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		log.Fatalf("migrate başlatılamadı: %v", err)
	}
	defer m.Close()

	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	case "version":
		v, dirty, verr := m.Version()
		if verr != nil {
			log.Fatalf("versiyon okunamadı: %v", verr)
		}
		log.Printf("versiyon=%d dirty=%v", v, dirty)
		return
	case "force":
		if len(os.Args) < 3 {
			log.Fatal("kullanım: force <versiyon>")
		}
		v, serr := strconv.Atoi(os.Args[2])
		if serr != nil {
			log.Fatalf("geçersiz versiyon: %v", serr)
		}
		if ferr := m.Force(v); ferr != nil {
			log.Fatalf("force başarısız: %v", ferr)
		}
		log.Printf("versiyon %d'e zorlandı (dirty temizlendi)", v)
		return
	default:
		log.Fatalf("bilinmeyen komut: %s (up|down|version|force)", cmd)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrate %s başarısız: %v", cmd, err)
	}
	log.Printf("migrate %s: tamam", cmd)
}

// loadDotEnv, path'teki KEY=VALUE satırlarını (yorumları atlayarak) ortama yükler.
// Zaten set olan değişkenlerin üzerine yazmaz. Dosya yoksa sessiz geçer.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}
