package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/mantrastra-567/shoppulse-ecommerce/config"
	"github.com/mantrastra-567/shoppulse-ecommerce/handlers"
	"github.com/mantrastra-567/shoppulse-ecommerce/middleware"
	"github.com/mantrastra-567/shoppulse-ecommerce/seed"
)

func main() {
	cfg := config.Load()
	if err := config.ConnectDB(); err != nil {
		log.Fatalf("[SETUP ERROR] %v", err)
	}
	if err := config.ConnectRedis(); err != nil {
		log.Printf("[Redis] Warning: %v", err)
	}

	seedCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	if err := seed.EnsureSeeded(seedCtx, config.MongoDB); err != nil {
		log.Printf("[Seed] Warning: %v", err)
	}
	cancel()

	if err := os.MkdirAll("uploads", 0755); err != nil {
		log.Printf("[Uploads] Warning: %v", err)
	}

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Handle("/samples/*", http.StripPrefix("/samples/", http.FileServer(http.Dir("assets/samples"))))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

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

	port := cfg.Port
	if port == "" {
		port = "5101"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("ShopPulse API listening on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-stopCtx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown error: %v", err)
	}
}