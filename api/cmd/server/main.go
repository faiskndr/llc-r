package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"llc-r/api/internal/config"
	"llc-r/api/internal/database"
	"llc-r/api/internal/router"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "run database table migrations and exit")
	seed := flag.Bool("seed", false, "run database seeder after migration")
	seedOnly := flag.Bool("seed-only", false, "run database migration and seeder, then exit")
	flag.Parse()

	cfg := config.Load()

	db, err := database.Connect(cfg.DBDSN)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("database migration error: %v", err)
	}
	log.Println("database migration completed")

	if *seed || *seedOnly {
		if err := database.Seed(db); err != nil {
			log.Fatalf("database seed error: %v", err)
		}
		log.Println("database seeding completed")
	}

	if *migrateOnly || *seedOnly {
		return
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(db),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("REST API server listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}

