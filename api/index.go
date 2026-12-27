package handler

import (
	"log"
	"net/http"
	"strings"
	"sync"

	"llc-r/backend/config"
	"llc-r/backend/database"
	apihandler "llc-r/backend/handler"
	"llc-r/backend/router"
)

var (
	initOnce   sync.Once
	apiRouter  http.Handler
	initErr    error
)

func initRouter() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBDSN)
	if err != nil {
		initErr = err
		log.Printf("vercel api init: database connection error: %v", err)
		return
	}

	if err := database.Migrate(db); err != nil {
		initErr = err
		log.Printf("vercel api init: database migration error: %v", err)
		return
	}

	if err := database.Seed(db); err != nil {
		initErr = err
		log.Printf("vercel api init: database seed error: %v", err)
		return
	}

	apiRouter = router.New(db)
}

// Handler is the Vercel Go Serverless Function entrypoint for /api/*.
func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(initRouter)

	if initErr != nil || apiRouter == nil {
		apihandler.WriteError(w, http.StatusInternalServerError, "failed to initialize API server")
		return
	}

	if subPath := r.URL.Query().Get("__path"); subPath != "" {
		q := r.URL.Query()
		q.Del("__path")
		r.URL.RawQuery = q.Encode()
		r.URL.Path = "/api/" + strings.TrimPrefix(subPath, "/")
	}

	apiRouter.ServeHTTP(w, r)
}
