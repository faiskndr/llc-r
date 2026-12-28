package router

import (
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"llc-r/backend/handler"
	"llc-r/backend/middleware"
)

func New(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	authHandler := handler.NewAuthHandler(db)
	courseHandler := handler.NewCourseHandler(db)
	dashboardHandler := handler.NewDashboardHandler(db)
	authMiddleware := middleware.AuthMiddleware(db)

	mux.HandleFunc("GET /api/health", handler.Health)

	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	// mux.HandleFunc("GET /api/auth/me", authHandler.Me)
	mux.Handle("GET /api/auth/me", authMiddleware(http.HandlerFunc(authHandler.Me)))
	mux.HandleFunc("POST /api/auth/logout", authHandler.Logout)

	mux.HandleFunc("GET /api/courses", courseHandler.List)
	mux.HandleFunc("GET /api/courses/{id}", courseHandler.GetByID)
	mux.HandleFunc("POST /api/courses", courseHandler.Create)
	mux.HandleFunc("PUT /api/courses/{id}", courseHandler.Update)
	mux.HandleFunc("DELETE /api/courses/{id}", courseHandler.Delete)

	mux.Handle("GET /api/dashboard/summary", authMiddleware(http.HandlerFunc(dashboardHandler.Summary)))
	mux.Handle("GET /api/dashboard/my-class", authMiddleware(http.HandlerFunc(dashboardHandler.MyClass)))
	mux.Handle("GET /api/dashboard/upcoming-class", authMiddleware(http.HandlerFunc(dashboardHandler.UpcomingClass)))
	mux.Handle("GET /api/dashboard/activity", authMiddleware(http.HandlerFunc(dashboardHandler.Activity)))

	return withLogging(middleware.CORSMiddleware(mux))
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}
