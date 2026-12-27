package router

import (
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"llc-r/api/internal/handler"
)

func New(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	authHandler := handler.NewAuthHandler(db)
	courseHandler := handler.NewCourseHandler(db)

	mux.HandleFunc("GET /api/health", handler.Health)

	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/auth/me", authHandler.Me)
	mux.HandleFunc("POST /api/auth/logout", authHandler.Logout)

	mux.HandleFunc("GET /api/courses", courseHandler.List)
	mux.HandleFunc("GET /api/courses/{id}", courseHandler.GetByID)
	mux.HandleFunc("POST /api/courses", courseHandler.Create)
	mux.HandleFunc("PUT /api/courses/{id}", courseHandler.Update)
	mux.HandleFunc("DELETE /api/courses/{id}", courseHandler.Delete)

	return withLogging(withCORS(mux))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}

