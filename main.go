package main

import (
	"log"
	"os"

	"be-test-ordent/internal/config"
	"be-test-ordent/internal/server"
	"be-test-ordent/internal/storage"
)

func main() {
	configPath := "config.yaml"
	if v := os.Getenv("APP_CONFIG"); v != "" {
		configPath = v
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	var store storage.Store
	if cfg.UseDatabase() {
		store, err = storage.NewPostgresStore(cfg.DSN())
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
		log.Print("using PostgreSQL storage")
	} else {
		store = storage.NewMemoryStore()
		log.Print("using in-memory storage")
	}

	srv := server.New(cfg, store)

	log.Printf("starting server on %s", srv.Addr())
	if err := srv.Router().Run(srv.Addr()); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}

