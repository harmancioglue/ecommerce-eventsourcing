package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/projection"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	httpserver "harmancioglue/ecommerce-eventsourcing/internal/platform/http"
	"harmancioglue/ecommerce-eventsourcing/internal/platform/http/handlers"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/config"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/database"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventbus"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("🚀 Starting Event Sourcing + CQRS E-Commerce API...")

	// Load configuration
	cfg := config.LoadConfig()
	logger.Info("📋 Configuration loaded",
		zap.String("environment", cfg.Environment),
		zap.String("port", cfg.Server.Port),
		zap.Bool("is_production", cfg.IsProduction()),
	)

	ctx := context.Background()

	// Initialize Event Store based on environment
	var eventStore eventstore.EnhancedEventStore
	var dbCleanup func() // Keep reference for cleanup

	if cfg.IsProduction() {
		// Production: Use PostgreSQL
		logger.Info("🗄️  Initializing PostgreSQL Event Store...")

		// Create database factory
		dbFactory := database.NewFactory(cfg, logger)

		// Create connection pool
		pool, err := dbFactory.CreatePostgreSQLPool(ctx)
		if err != nil {
			logger.Fatal("❌ Failed to create PostgreSQL pool", zap.Error(err))
		}

		// Set cleanup function
		dbCleanup = func() {
			pool.Close()
			logger.Info("✅ Database connection pool closed")
		}

		// Run migrations
		migrationManager := database.NewMigrationManager(cfg, logger)
		if err := migrationManager.RunMigrations(ctx); err != nil {
			logger.Fatal("❌ Failed to run migrations", zap.Error(err))
		}
		logger.Info("✅ Database migrations completed")

		// Create PostgreSQL event store
		eventStore = eventstore.NewPostgreSQLEventStore(pool)
		logger.Info("✅ PostgreSQL Event Store initialized")

		// Log connection pool stats
		dbFactory.LogPoolStats(pool)
	} else {
		// Development: Use In-Memory
		logger.Info("💾 Using In-Memory Event Store (Development Mode)")
		eventStore = eventstore.NewEnhancedInMemoryEventStore()
		logger.Info("✅ In-Memory Event Store initialized")
		dbCleanup = func() {} // No cleanup needed for in-memory
	}

	// Initialize Read Model
	cartReadModel := readmodel.NewCartReadModel()
	logger.Info("✅ Cart Read Model initialized")

	// Initialize EventBus
	eventBus := eventbus.NewInMemoryEventBus()
	logger.Info("✅ Event Bus initialized")

	// Initialize Projection (connects Write ↔ Read)
	cartProjection := projection.NewCartProjection(eventStore, cartReadModel)
	logger.Info("✅ Cart Projection initialized")

	// Subscribe projection to events (Event Handlers)
	eventBus.Subscribe("cart.ProductAddedToCart", cartProjection.HandleProductAddedEvent)
	eventBus.Subscribe("cart.ProductRemovedFromCart", cartProjection.HandleProductRemovedEvent)
	eventBus.Subscribe("cart.CartCleared", cartProjection.HandleCartClearedEvent)
	logger.Info("✅ Event subscriptions configured")

	// Start EventBus
	eventBus.Start(ctx)
	logger.Info("✅ Event Bus started")

	// Initialize CQRS Handlers
	commandHandler := command.NewCartCommandHandler(eventStore, eventBus)
	queryHandler := query.NewCartQueryHandler(cartReadModel)
	logger.Info("✅ Command & Query Handlers initialized")

	// Initialize HTTP Handlers
	cartHandlers := handlers.NewCartHandlers(commandHandler, queryHandler)
	logger.Info("✅ HTTP Handlers initialized")

	// Initialize HTTP Server
	server := httpserver.NewServer(cartHandlers)
	logger.Info("✅ HTTP Server initialized")

	// Start server in goroutine
	go func() {
		port := cfg.Server.Port
		logger.Info("🚀 Server starting", zap.String("port", port))
		logger.Info("🔗 Health check", zap.String("url", "http://localhost:"+port+"/health"))
		logger.Info("📚 API endpoints:")
		logger.Info("   POST", zap.String("url", "http://localhost:"+port+"/api/v1/cart/add-product"))
		logger.Info("   DELETE", zap.String("url", "http://localhost:"+port+"/api/v1/cart/remove-product"))
		logger.Info("   DELETE", zap.String("url", "http://localhost:"+port+"/api/v1/cart/clear"))
		logger.Info("   GET", zap.String("url", "http://localhost:"+port+"/api/v1/cart/{customerID}"))
		logger.Info("   GET", zap.String("url", "http://localhost:"+port+"/api/v1/cart/stats/active-count"))

		if err := server.Start(port); err != nil {
			logger.Fatal("❌ Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("🛑 Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop EventBus
	if err := eventBus.Stop(shutdownCtx); err != nil {
		logger.Error("⚠️  EventBus stop error", zap.Error(err))
	}
	logger.Info("✅ Event Bus stopped")

	// Stop HTTP Server
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("❌ Server shutdown error", zap.Error(err))
	}

	// Close Event Store
	eventStore.Close()

	// Close database resources
	dbCleanup()

	logger.Info("✅ Server exited gracefully")
}

// getPort function is now handled by config package
