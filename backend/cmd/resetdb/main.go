package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"finans-app-backend/infrastructure/config"

	"github.com/jackc/pgx/v5"
)

// Veri sıfırlama aracı: public şemasındaki users dışındaki TÜM tabloların
// verisini siler (şema/tablolar kalır). Kullanıcı hesapları korunur; geri
// kalan her şey (hesaplar, işlemler, yatırımlar, kategoriler, borçlar,
// hedefler, ayarlar, oturumlar…) boşaltılır. Geri alınamaz.
//
// Kullanım (backend/ dizininde, DATABASE_URL .env'den okunur):
//
//	go run ./cmd/resetdb          # sadece silinecek tabloları listeler (kuru çalıştırma)
//	go run ./cmd/resetdb --yes    # verileri gerçekten siler
//
// schema_migrations korunur, yani migration versiyonu değişmez.
var keepTables = map[string]bool{
	"users":             true,
	"schema_migrations": true,
}

func main() {
	yes := flag.Bool("yes", false, "verileri gerçekten sil (yoksa sadece listeler)")
	flag.Parse()

	config.LoadDotEnv(".env")
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL boş — backend/.env dolu mu, backend/ dizininde mi çalıştırıyorsun?")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, `
		SELECT tablename FROM pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename`)
	if err != nil {
		log.Fatalf("tablolar listelenemedi: %v", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Fatal(err)
		}
		if !keepTables[name] {
			tables = append(tables, pgx.Identifier{"public", name}.Sanitize())
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	if len(tables) == 0 {
		fmt.Println("Silinecek tablo yok.")
		return
	}

	fmt.Printf("Korunacak: users, schema_migrations\nBoşaltılacak %d tablo:\n", len(tables))
	for _, t := range tables {
		fmt.Println("  -", t)
	}

	if !*yes {
		fmt.Println("\nKuru çalıştırma — hiçbir şey silinmedi. Silmek için: go run ./cmd/resetdb --yes")
		return
	}

	// Tek TRUNCATE: listedeki tablolar arasındaki foreign key'ler sorun olmaz.
	// CASCADE bilinçli olarak YOK — users'ı etkileyecek bir bağımlılık olursa
	// komut hata verip hiçbir şeyi silmez.
	stmt := "TRUNCATE TABLE " + strings.Join(tables, ", ") + " RESTART IDENTITY"
	if _, err := conn.Exec(ctx, stmt); err != nil {
		log.Fatalf("sıfırlama başarısız, hiçbir veri silinmedi: %v", err)
	}
	fmt.Printf("\nTamam: %d tablo boşaltıldı, kullanıcılar korundu.\n", len(tables))
}
