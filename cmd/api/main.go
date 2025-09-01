package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/projection"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	httpserver "harmancioglue/ecommerce-eventsourcing/internal/platform/http"
	"harmancioglue/ecommerce-eventsourcing/internal/platform/http/handlers"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventbus"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

func main() {
	log.Println("Starting Event Sourcing + CQRS E-Commerce API...")

	// Initialize Event Store
	eventStore := eventstore.NewInMemoryEventStore()
	log.Println("✅ Event Store initialized")

	// Initialize Read Model
	cartReadModel := readmodel.NewCartReadModel()
	log.Println("✅ Cart Read Model initialized")

	// Initialize EventBus
	eventBus := eventbus.NewInMemoryEventBus()
	log.Println("✅ Event Bus initialized")

	// Initialize Projection (connects Write ↔ Read)
	cartProjection := projection.NewCartProjection(eventStore, cartReadModel)
	log.Println("✅ Cart Projection initialized")

	// Subscribe projection to events (Event Handlers)
	eventBus.Subscribe("cart.ProductAddedToCart", cartProjection.HandleProductAddedEvent)
	eventBus.Subscribe("cart.ProductRemovedFromCart", cartProjection.HandleProductRemovedEvent)
	eventBus.Subscribe("cart.CartCleared", cartProjection.HandleCartClearedEvent)
	log.Println("✅ Event subscriptions configured")

	// Start EventBus
	ctx := context.Background()
	eventBus.Start(ctx)
	log.Println("✅ Event Bus started")

	// Initialize CQRS Handlers
	commandHandler := command.NewCartCommandHandler(eventStore, eventBus)
	queryHandler := query.NewCartQueryHandler(cartReadModel)
	log.Println("✅ Command & Query Handlers initialized")

	// Initialize HTTP Handlers
	cartHandlers := handlers.NewCartHandlers(commandHandler, queryHandler)
	log.Println("✅ HTTP Handlers initialized")

	// Initialize HTTP Server
	server := httpserver.NewServer(cartHandlers)
	log.Println("✅ HTTP Server initialized")

	// Start server in goroutine
	go func() {
		port := getPort()
		log.Printf("🚀 Server starting on port %s", port)
		log.Printf("🔗 Health check: http://localhost:%s/health", port)
		log.Printf("📚 API endpoints:")
		log.Printf("   POST   http://localhost:%s/api/v1/cart/add-product", port)
		log.Printf("   DELETE http://localhost:%s/api/v1/cart/remove-product", port)
		log.Printf("   DELETE http://localhost:%s/api/v1/cart/clear", port)
		log.Printf("   GET    http://localhost:%s/api/v1/cart/{customerID}", port)
		log.Printf("   GET    http://localhost:%s/api/v1/cart/stats/active-count", port)

		if err := server.Start(port); err != nil {
			log.Fatalf("❌ Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Stop EventBus
	if err := eventBus.Stop(ctx); err != nil {
		log.Printf("⚠️  EventBus stop error: %v", err)
	}
	log.Println("✅ Event Bus stopped")

	// Stop HTTP Server
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited gracefully")
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}
