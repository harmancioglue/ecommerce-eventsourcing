package http

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"harmancioglue/ecommerce-eventsourcing/internal/platform/http/handlers"
)

type Server struct {
	app          *fiber.App
	cartHandlers *handlers.CartHandlers
}

func NewServer(cartHandlers *handlers.CartHandlers) *Server {
	app := fiber.New(fiber.Config{
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	server := &Server{
		app:          app,
		cartHandlers: cartHandlers,
	}

	// Setup routes
	server.setupRoutes()

	return server
}

func (s *Server) setupRoutes() {
	// Health check
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"status": "ok"})
	})

	// Cart API routes
	cartAPI := s.app.Group("/api/v1/cart")

	// Command endpoints (Write)
	cartAPI.Post("/add-product", s.cartHandlers.AddProduct)
	cartAPI.Delete("/remove-product", s.cartHandlers.RemoveProduct)
	cartAPI.Delete("/clear", s.cartHandlers.Clear)

	// Query endpoints (Read)
	cartAPI.Get("/:customerID", s.cartHandlers.GetCart)
	cartAPI.Get("/stats/active-count", s.cartHandlers.GetActiveCartsCount)
}

func (s *Server) Start(port string) error {
	return s.app.Listen(":" + port)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.app.Shutdown()
}

// GetApp returns the underlying fiber app for testing
func (s *Server) GetApp() *fiber.App {
	return s.app
}
