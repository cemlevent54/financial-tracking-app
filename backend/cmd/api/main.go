package main

import (
	"context"
	"finans-app-backend/infrastructure/config"
	"finans-app-backend/infrastructure/db"
	internalhttp "finans-app-backend/internal/http"
	"finans-app-backend/internal/modules/auth"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	config.LoadDotEnv(".env")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("Veritabanı bağlantı hatası: %v", err)
	}
	defer pool.Close()

	// Init modules
	authRepo := auth.NewRepository(pool)
	authSvc := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authSvc)

	r := internalhttp.NewRouter(authHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
