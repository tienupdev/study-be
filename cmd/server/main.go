// Command server starts the study-db HTTP API. It connects to PostgreSQL
// (Supabase-compatible), applies pending migrations, and then serves the REST API.
package main

import (
	"log"
	"net/http"

	"study-db/internal/config"
	"study-db/internal/database"
	"study-db/internal/handler"
	"study-db/internal/repository"
	"study-db/internal/storage"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
	log.Println("migrations applied successfully")

	repo := repository.NewPatientRepository(db)
	store := &storage.Storage{PublicDir: cfg.PublicDir}
	h := handler.New(repo, store)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	addr := ":" + cfg.ServerPort
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler.CORS(mux)); err != nil {
		log.Fatalf("server: %v", err)
	}
}
