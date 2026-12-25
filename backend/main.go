package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/mantrastra-567/shoppulse-ecommerce/config"
	"github.com/mantrastra-567/shoppulse-ecommerce/handlers"
	"github.com/mantrastra-567/shoppulse-ecommerce/middleware"
	"github.com/mantrastra-567/shoppulse-ecommerce/seed"
)

func safeFileServer(prefix, dir string, sandbox bool) http.Handler {
	fs := http.StripPrefix(prefix, http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, prefix)
		if rel == "" || strings.HasSuffix(rel, "/") || strings.Contains(rel, "..") {
			http.NotFound(w, r)
			return
		}
		target := filepath.Join(dir, filepath.Clean(rel))
		info, err := os.Stat(target)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if sandbox {
			w.Header().Set("Content-Security-Policy", "sandbox")
		}
		fs.ServeHTTP(w, r)
	})
}

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Fatalf("[SETUP ERROR] %v", err)
	}
	_ = config.ConnectRedis()

	seedCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	if err := seed.EnsureSeeded(seedCtx, config.MongoDB); err != nil {
		log.Printf("[Seed] Warning: %v", err)
	}
	cancel()

	_ = os.MkdirAll("uploads", 0755)

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Handle("/samples/*", safeFileServer("/samples/", "assets/samples", false))
	r.Handle("/uploads/*", safeFileServer("/uploads/", "uploads", true))

	r.Get("/api/health", handlers.Health)
	r.Post("/api/auth/register", handlers.Register)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/upload", handlers.UploadImage)

	r.Get("/api/products", handlers.ListItems)
	r.Get("/api/products/trending", handlers.GetTrending)
	r.Get("/api/products/{id}", handlers.GetItem)

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/api/auth/me", handlers.GetMe)
		r.Post("/api/orders", handlers.CreateRecord)
		r.Get("/api/orders/my", handlers.ListMyRecords)
		r.Get("/api/orders/{id}", handlers.GetRecordByID)
		r.Put("/api/orders/{id}/cancel", handlers.CancelRecord)

		r.With(middleware.AdminOnly).Get("/api/admin/stats", handlers.AdminStats)
		r.With(middleware.AdminOnly).Post("/api/products", handlers.CreateItem)
		r.With(middleware.AdminOnly).Put("/api/products/{id}", handlers.UpdateItem)
		r.With(middleware.AdminOnly).Delete("/api/products/{id}", handlers.DeleteItem)
		r.With(middleware.AdminOnly).Get("/api/admin/records", handlers.AdminListRecords)
		r.With(middleware.AdminOnly).Put("/api/orders/{id}/status", handlers.UpdateRecordStatus)
		r.With(middleware.AdminOnly).Get("/api/admin/users", handlers.ListAdminUsers)
		r.With(middleware.AdminOnly).Post("/api/admin/users/{id}/reset-password", handlers.ResetUserPassword)
		r.With(middleware.AdminOnly).Get("/api/admin/audit", handlers.GetAuditLogs)
		r.With(middleware.SuperAdminOnly).Post("/api/admin/admins", handlers.CreateAdminUser)
		r.With(middleware.SuperAdminOnly).Delete("/api/admin/admins/{id}", handlers.DeleteAdminUser)
	})

	log.Printf("ShopPulse API listening on http://localhost:%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
