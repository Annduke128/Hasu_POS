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
	"github.com/annduke/hasu-pos/backend/internal/conflicts"
	"github.com/annduke/hasu-pos/backend/internal/db"
	"github.com/annduke/hasu-pos/backend/internal/einvoice"
	"github.com/annduke/hasu-pos/backend/internal/inventory"
	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/annduke/hasu-pos/backend/internal/orders"
	"github.com/annduke/hasu-pos/backend/internal/promotions"
	"github.com/annduke/hasu-pos/backend/internal/redis"
	"github.com/annduke/hasu-pos/backend/internal/reports"
	"github.com/annduke/hasu-pos/backend/internal/returns"
	"github.com/annduke/hasu-pos/backend/internal/sync"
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

	// Initialize conflicts (SKU conflict workflow)
	conflictsService := conflicts.NewService(pool)
	conflictsHandler := conflicts.NewHandler(conflictsService)

	// Initialize inventory
	inventoryService := inventory.NewService(pool)
	inventoryHandler := inventory.NewHandler(inventoryService)

	// Initialize promotions
	promotionsService := promotions.NewService(pool)
	promotionsHandler := promotions.NewHandler(promotionsService)

	// Initialize orders (depends on inventory + promotions)
	ordersService := orders.NewService(pool, inventoryService, promotionsService)
	ordersHandler := orders.NewHandler(ordersService)

	// Initialize returns (depends on inventory + promotions)
	returnsService := returns.NewService(pool, inventoryService, promotionsService)
	returnsHandler := returns.NewHandler(returnsService)

	// Initialize reports
	reportsService := reports.NewService(pool)
	reportsHandler := reports.NewHandler(reportsService)

	// Initialize e-invoice
	einvoiceService := einvoice.NewService(pool)
	einvoiceHandler := einvoice.NewHandler(einvoiceService)

	// Initialize sync
	syncService := sync.NewService(pool)
	syncHandler := sync.NewHandler(syncService)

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

				// SKU Conflicts (branch-side: create override, submit local, list)
				r.Route("/conflicts", func(r chi.Router) {
					r.Get("/", conflictsHandler.ListConflicts)
					r.Post("/override", conflictsHandler.CreateOverride)
					r.Post("/submit-local", conflictsHandler.SubmitLocalSKU)
				})

				// Inventory
				r.Route("/inventory", func(r chi.Router) {
					r.Get("/", inventoryHandler.ListInventory)
					r.Post("/import", inventoryHandler.ImportStock)
					r.Get("/negative", inventoryHandler.GetNegativeStock)
					r.Route("/{productID}", func(r chi.Router) {
						r.Get("/", inventoryHandler.GetStock)
						r.Post("/adjust", inventoryHandler.AdjustStock)
						r.Get("/adjustments", inventoryHandler.GetAdjustments)
					})
				})

				// Promotions (branch view)
				r.Get("/promotions", promotionsHandler.ListPromotions)

				// Orders
				r.Route("/orders", func(r chi.Router) {
					r.Get("/", ordersHandler.ListOrders)
					r.Post("/", ordersHandler.CreateOrder)
					r.Get("/{orderID}", ordersHandler.GetOrder)
				})

				// Returns
				r.Route("/returns", func(r chi.Router) {
					r.Get("/", returnsHandler.ListReturns)
					r.Post("/", returnsHandler.CreateReturn)
					r.Get("/{returnID}", returnsHandler.GetReturn)
				})

				// Reports (branch-scoped)
				r.Route("/reports", func(r chi.Router) {
					r.Get("/sales", reportsHandler.GetSalesReport)
					r.Get("/negative-stock", reportsHandler.GetNegativeStockReport)
				})

				// E-invoice previews
				r.Route("/einvoice", func(r chi.Router) {
					r.Get("/", einvoiceHandler.ListPreviews)
					r.Post("/", einvoiceHandler.CreatePreview)
					r.Get("/{previewID}", einvoiceHandler.GetPreview)
					r.Patch("/{previewID}/preview", einvoiceHandler.MarkPreviewed)
				})

				// Sync (offline push/pull)
				r.Route("/sync", func(r chi.Router) {
					r.Post("/push", syncHandler.Push)
					r.Get("/pull", syncHandler.Pull)
					r.Get("/status", syncHandler.GetStatus)
					r.Get("/queue", syncHandler.ListQueue)
					r.Post("/retry", syncHandler.RetryFailed)
				})
			})

			// HQ routes (hq_admin only)
			r.Route("/hq", func(r chi.Router) {
				r.Use(middleware.RequireHQ)

				// Read-only HQ routes
				r.Group(func(r chi.Router) {
					r.Use(middleware.HQReadOnly)
					r.Get("/products", catalogHandler.HQListProducts)
				})

				// SKU Conflict resolution (HQ resolves conflicts)
				r.Route("/conflicts", func(r chi.Router) {
					r.Get("/pending", conflictsHandler.ListPendingConflicts)
					r.Get("/{conflictID}", conflictsHandler.GetConflict)
					r.Post("/{conflictID}/resolve", conflictsHandler.ResolveConflict)
				})

				// Promotions management (HQ creates/manages promotions)
				r.Route("/promotions", func(r chi.Router) {
					r.Post("/", promotionsHandler.CreatePromotion)
					r.Get("/{promotionID}", promotionsHandler.GetPromotion)
					r.Put("/{promotionID}", promotionsHandler.UpdatePromotion)
					r.Patch("/{promotionID}/toggle", promotionsHandler.TogglePromotion)
					r.Delete("/{promotionID}", promotionsHandler.DeletePromotion)
				})

				// HQ Reports (cross-branch)
				r.Route("/reports", func(r chi.Router) {
					r.Get("/sales", reportsHandler.GetHQSalesReport)
					r.Get("/consolidated", reportsHandler.GetConsolidatedReport)
					r.Get("/negative-stock", reportsHandler.GetHQNegativeStock)
				})
			})

			// Promotions calculation (any authenticated user — branch needs this for orders)
			r.Post("/promotions/calculate", promotionsHandler.CalculatePromotions)

			// Export routes (require API key + HQ role)
			r.Route("/export", func(r chi.Router) {
				r.Use(middleware.RequireHQ)
				r.Use(middleware.APIKeyAuth(exportAPIKey))
				r.Get("/orders", reportsHandler.ExportOrders)
				r.Get("/returns", reportsHandler.ExportReturns)
				r.Get("/inventory", reportsHandler.ExportInventory)
				r.Get("/products", reportsHandler.ExportProducts)
				r.Get("/promotions", reportsHandler.ExportPromotions)
				r.Get("/negative-stock", reportsHandler.ExportNegativeStock)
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
