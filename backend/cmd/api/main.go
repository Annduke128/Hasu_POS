package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/annduke/hasu-pos/backend/internal/auth"
	"github.com/annduke/hasu-pos/backend/internal/catalog"
	"github.com/annduke/hasu-pos/backend/internal/db"
	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/annduke/hasu-pos/backend/internal/redis"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

type healthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
	DB     string `json:"db"`
	Redis  string `json:"redis"`
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	// Connect to database
	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close(pool)
	log.Println("Database connected")

	// Run migrations
	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	if err := db.RunMigrations(pool, migrationsDir); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}
	log.Println("Migrations applied")

	// Connect to Redis
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	redisClient, err := redis.Connect(ctx, redisURL)
	if err != nil {
		log.Fatalf("redis connection failed: %v", err)
	}
	defer redisClient.Close()
	log.Println("Redis connected")

	// Initialize auth
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-prod"
		log.Println("WARNING: using default JWT_SECRET, set in production!")
	}
	authService := auth.NewService(pool, redisClient, jwtSecret)
	authHandler := auth.NewHandler(authService)

	// Initialize catalog
	catalogService := catalog.NewService(pool)
	catalogHandler := catalog.NewHandler(catalogService)

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-API-Key"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "ok"
		if err := pool.Ping(r.Context()); err != nil {
			dbStatus = "error"
		}
		redisStatus := "ok"
		if err := redisClient.Ping(r.Context()); err != nil {
			redisStatus = "error"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(healthResponse{
			Status: "ok",
			Time:   time.Now().UTC().Format(time.RFC3339),
			DB:     dbStatus,
			Redis:  redisStatus,
		})
	})

	// Export API key
	exportAPIKey := os.Getenv("EXPORT_API_KEY")
	if exportAPIKey == "" {
		exportAPIKey = "dev-export-key-change-in-prod"
		log.Println("WARNING: using default EXPORT_API_KEY, set in production!")
	}

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/forgot-password", authHandler.ForgotPassword)
		})

		// Protected routes (require valid JWT)
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(authService))

			// Auth actions
			r.Post("/auth/logout", authHandler.Logout)

			// Branch-scoped routes (branch users only see their data)
			r.Route("/branches/{branchID}", func(r chi.Router) {
				r.Use(middleware.BranchIsolation)

				// Products (catalog)
				r.Route("/products", func(r chi.Router) {
					r.Get("/", catalogHandler.ListProducts)
					r.Post("/", catalogHandler.CreateProduct)
					r.Get("/barcode/{barcode}", catalogHandler.LookupByBarcode)
					r.Route("/{productID}", func(r chi.Router) {
						r.Get("/", catalogHandler.GetProduct)
						r.Put("/", catalogHandler.UpdateProduct)
						r.Delete("/", catalogHandler.DeleteProduct)
						// Branch price overrides
						r.Get("/price", catalogHandler.GetBranchPrice)
						r.Put("/price", catalogHandler.SetBranchPrice)
						r.Delete("/price", catalogHandler.DeleteBranchPrice)
					})
				})
			})

			// HQ routes (hq_admin only)
			r.Route("/hq", func(r chi.Router) {
				r.Use(middleware.RequireHQ)
				r.Use(middleware.HQReadOnly)

				// HQ product list (all products across system)
				r.Get("/products", catalogHandler.HQListProducts)
			})

			// Export routes (require API key + HQ role)
			r.Route("/export", func(r chi.Router) {
				r.Use(middleware.RequireHQ)
				r.Use(middleware.APIKeyAuth(exportAPIKey))
				// Placeholder — will be replaced by export routes
				r.Get("/", func(w http.ResponseWriter, r *http.Request) {
					respondJSON(w, http.StatusOK, map[string]string{
						"message": "export placeholder",
					})
				})
			})
		})
	})

	addr := ":" + port
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}
	}()

	log.Printf("API server listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
