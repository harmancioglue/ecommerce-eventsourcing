package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/projection"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	httpserver "harmancioglue/ecommerce-eventsourcing/internal/platform/http"
	"harmancioglue/ecommerce-eventsourcing/internal/platform/http/handlers"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventbus"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

// setupTestServer creates a complete HTTP server for testing
func setupTestServer() (*fiber.App, func()) {
	// Create CQRS system
	eventStore := eventstore.NewInMemoryEventStore()
	cartReadModel := readmodel.NewCartReadModel()
	eventBus := eventbus.NewInMemoryEventBus()
	cartProjection := projection.NewCartProjection(eventStore, cartReadModel)

	// Setup event subscriptions
	eventBus.Subscribe("cart.ProductAddedToCart", cartProjection.HandleProductAddedEvent)
	eventBus.Subscribe("cart.ProductRemovedFromCart", cartProjection.HandleProductRemovedEvent)
	eventBus.Subscribe("cart.CartCleared", cartProjection.HandleCartClearedEvent)

	// Start event bus
	ctx := context.Background()
	eventBus.Start(ctx)

	// Create handlers
	commandHandler := command.NewCartCommandHandler(eventStore, eventBus)
	queryHandler := query.NewCartQueryHandler(cartReadModel)
	cartHandlers := handlers.NewCartHandlers(commandHandler, queryHandler)

	// Create server
	server := httpserver.NewServer(cartHandlers)

	// Return cleanup function
	cleanup := func() {
		eventBus.Stop(ctx)
	}

	// Return cleanup function
	return server.GetApp(), cleanup
}

func TestAPI_AddProductToCart_Success(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	// Request payload
	addProductReq := command.AddProductToCartCommand{
		CustomerID:  "test-customer-123",
		ProductID:   "prod-456",
		ProductName: "Test Laptop",
		Quantity:    1,
		Price:       999.99,
	}

	payload, _ := json.Marshal(addProductReq)

	// Make request
	req := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 201 {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}

	// Parse response
	var responseBody map[string]string
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &responseBody)

	if responseBody["message"] != "Product added to cart successfully" {
		t.Errorf("Unexpected response message: %s", responseBody["message"])
	}
}

func TestAPI_AddProductToCart_ValidationError(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	// Invalid request - empty customer ID
	addProductReq := command.AddProductToCartCommand{
		CustomerID:  "", // Invalid
		ProductID:   "prod-456",
		ProductName: "Test Laptop",
		Quantity:    1,
		Price:       999.99,
	}

	payload, _ := json.Marshal(addProductReq)

	// Make request
	req := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify error response
	if resp.StatusCode != 400 {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}

	var responseBody map[string]string
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &responseBody)

	if responseBody["error"] == "" {
		t.Error("Expected error message in response")
	}
}

func TestAPI_GetCart_Success(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	customerID := "test-customer-123"

	// Add a product first
	addProductReq := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-456",
		ProductName: "Test Laptop",
		Quantity:    2,
		Price:       999.99,
	}

	payload, _ := json.Marshal(addProductReq)
	req := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Get cart
	getReq := httptest.NewRequest("GET", "/api/v1/cart/"+customerID, nil)
	resp, err := app.Test(getReq)
	if err != nil {
		t.Fatalf("Get cart request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Parse response
	var cartResponse query.CartResponse
	body, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &cartResponse)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify cart data
	if cartResponse.CustomerID != customerID {
		t.Errorf("Expected CustomerID %s, got %s", customerID, cartResponse.CustomerID)
	}

	if len(cartResponse.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(cartResponse.Items))
	}

	if cartResponse.Items[0].ProductID != "prod-456" {
		t.Errorf("Expected ProductID 'prod-456', got %s", cartResponse.Items[0].ProductID)
	}

	if cartResponse.Total != 1999.98 {
		t.Errorf("Expected total 1999.98, got %f", cartResponse.Total)
	}

	if cartResponse.ItemCount != 2 {
		t.Errorf("Expected item count 2, got %d", cartResponse.ItemCount)
	}

	if cartResponse.IsEmpty {
		t.Error("Cart should not be empty")
	}
}

func TestAPI_GetCart_EmptyCart(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	// Get cart for customer with no items
	req := httptest.NewRequest("GET", "/api/v1/cart/empty-customer", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var cartResponse query.CartResponse
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &cartResponse)

	if cartResponse.CustomerID != "empty-customer" {
		t.Errorf("Expected CustomerID 'empty-customer', got %s", cartResponse.CustomerID)
	}

	if len(cartResponse.Items) != 0 {
		t.Errorf("Expected empty cart, got %d items", len(cartResponse.Items))
	}

	if cartResponse.Total != 0 {
		t.Errorf("Expected total 0, got %f", cartResponse.Total)
	}

	if !cartResponse.IsEmpty {
		t.Error("Empty cart should have IsEmpty=true")
	}
}

func TestAPI_RemoveProductFromCart_Success(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	customerID := "test-customer-456"

	// Add product first
	addProductReq := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-123",
		ProductName: "Test Product",
		Quantity:    1,
		Price:       50.0,
	}

	payload, _ := json.Marshal(addProductReq)
	req := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Remove product
	removeProductReq := command.RemoveProductFromCartCommand{
		CustomerID: customerID,
		ProductID:  "prod-123",
	}

	payload, _ = json.Marshal(removeProductReq)
	req = httptest.NewRequest("DELETE", "/api/v1/cart/remove-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Remove product request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestAPI_ClearCart_Success(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	customerID := "test-customer-789"

	// Clear cart
	clearCartReq := command.ClearCartCommand{
		CustomerID: customerID,
	}

	payload, _ := json.Marshal(clearCartReq)
	req := httptest.NewRequest("DELETE", "/api/v1/cart/clear", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Clear cart request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var responseBody map[string]string
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &responseBody)

	if responseBody["message"] != "Cart cleared successfully" {
		t.Errorf("Unexpected response message: %s", responseBody["message"])
	}
}

func TestAPI_GetActiveCartsCount(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	// First verify count is 0
	req := httptest.NewRequest("GET", "/api/v1/cart/stats/active-count", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Initial count request failed: %v", err)
	}
	defer resp.Body.Close()

	var initialResponse map[string]int
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &initialResponse)

	if initialResponse["total"] != 0 {
		t.Errorf("Expected 0 initial active carts, got %d", initialResponse["total"])
	}

	// Add product to create one active cart
	addProductReq := command.AddProductToCartCommand{
		CustomerID:  "count-test-customer",
		ProductID:   "prod-1",
		ProductName: "Product 1",
		Quantity:    1,
		Price:       50.0,
	}

	payload, _ := json.Marshal(addProductReq)
	reqAdd := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	reqAdd.Header.Set("Content-Type", "application/json")
	app.Test(reqAdd)

	// Wait for async processing
	time.Sleep(150 * time.Millisecond)

	// Get active carts count after adding
	req = httptest.NewRequest("GET", "/api/v1/cart/stats/active-count", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("Final count request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var finalResponse map[string]int
	body, _ = io.ReadAll(resp.Body)
	json.Unmarshal(body, &finalResponse)

	if finalResponse["total"] != 1 {
		t.Errorf("Expected 1 active cart, got %d", finalResponse["total"])
	}
}

func TestAPI_HealthCheck(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	// Health check
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Health check request failed: %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var healthResponse map[string]string
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &healthResponse)

	if healthResponse["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %s", healthResponse["status"])
	}
}

func TestAPI_FullWorkflow(t *testing.T) {
	// Setup
	app, cleanup := setupTestServer()
	defer cleanup()

	customerID := "workflow-test-customer"

	// 1. Add first product
	addReq1 := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-1",
		ProductName: "Product 1",
		Quantity:    2,
		Price:       50.0,
	}
	payload, _ := json.Marshal(addReq1)
	req := httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// 2. Add second product
	addReq2 := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-2",
		ProductName: "Product 2",
		Quantity:    1,
		Price:       100.0,
	}
	payload, _ = json.Marshal(addReq2)
	req = httptest.NewRequest("POST", "/api/v1/cart/add-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// 3. Get cart and verify
	req = httptest.NewRequest("GET", "/api/v1/cart/"+customerID, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Get cart failed: %v", err)
	}

	var cartResponse query.CartResponse
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &cartResponse)

	if len(cartResponse.Items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(cartResponse.Items))
	}

	if cartResponse.Total != 200.0 {
		t.Errorf("Expected total 200.0, got %f", cartResponse.Total)
	}

	// 4. Remove one product
	removeReq := command.RemoveProductFromCartCommand{
		CustomerID: customerID,
		ProductID:  "prod-1",
	}
	payload, _ = json.Marshal(removeReq)
	req = httptest.NewRequest("DELETE", "/api/v1/cart/remove-product", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	app.Test(req)

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// 5. Get cart and verify removal
	req = httptest.NewRequest("GET", "/api/v1/cart/"+customerID, nil)
	resp, _ = app.Test(req)
	body, _ = io.ReadAll(resp.Body)
	json.Unmarshal(body, &cartResponse)

	if len(cartResponse.Items) != 1 {
		t.Errorf("Expected 1 item after removal, got %d", len(cartResponse.Items))
	}

	if cartResponse.Items[0].ProductID != "prod-2" {
		t.Errorf("Expected remaining product 'prod-2', got %s", cartResponse.Items[0].ProductID)
	}

	if cartResponse.Total != 100.0 {
		t.Errorf("Expected total 100.0 after removal, got %f", cartResponse.Total)
	}
}
