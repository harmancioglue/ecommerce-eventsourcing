package integration

import (
	"context"
	"testing"
	"time"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/projection"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventbus"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
	"harmancioglue/ecommerce-eventsourcing/test/testhelpers"
)

// setupCQRSSystem creates a complete CQRS system for testing
func setupCQRSSystem() (*command.CartCommandHandler, *query.CartQueryHandler, eventbus.EventBus, func()) {
	// Create components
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

	// Return cleanup function
	cleanup := func() {
		eventBus.Stop(ctx)
	}

	return commandHandler, queryHandler, eventBus, cleanup
}

func TestCQRSFlow_AddProductToCart(t *testing.T) {
	// Setup
	commandHandler, queryHandler, _, cleanup := setupCQRSSystem()
	defer cleanup()

	ctx := context.Background()
	customerID := "test-customer-123"

	// Execute command
	addCmd := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-1",
		ProductName: "Test Product",
		Quantity:    2,
		Price:       50.0,
	}

	err := commandHandler.AddProductToCart(ctx, addCmd)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Execute query
	getCartQuery := query.GetCartQuery{CustomerID: customerID}
	response := queryHandler.GetCart(getCartQuery)

	// Verify
	if response.CustomerID != customerID {
		t.Errorf("Expected CustomerID %s, got %s", customerID, response.CustomerID)
	}

	if len(response.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(response.Items))
	}

	item := response.Items[0]
	if item.ProductID != "prod-1" {
		t.Errorf("Expected ProductID 'prod-1', got %s", item.ProductID)
	}

	if item.Quantity != 2 {
		t.Errorf("Expected quantity 2, got %d", item.Quantity)
	}

	if response.Total != 100.0 {
		t.Errorf("Expected total 100.0, got %f", response.Total)
	}

	if response.ItemCount != 2 {
		t.Errorf("Expected item count 2, got %d", response.ItemCount)
	}

	if response.IsEmpty {
		t.Error("Cart should not be empty")
	}
}

func TestCQRSFlow_CompleteCartLifecycle(t *testing.T) {
	// Setup
	commandHandler, queryHandler, _, cleanup := setupCQRSSystem()
	defer cleanup()

	ctx := context.Background()
	customerID := "test-customer-456"

	// 1. Add first product
	addCmd1 := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-1",
		ProductName: "Product 1",
		Quantity:    2,
		Price:       50.0,
	}
	err := commandHandler.AddProductToCart(ctx, addCmd1)
	if err != nil {
		t.Fatalf("Add product 1 failed: %v", err)
	}

	// 2. Add second product
	addCmd2 := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-2",
		ProductName: "Product 2",
		Quantity:    1,
		Price:       100.0,
	}
	err = commandHandler.AddProductToCart(ctx, addCmd2)
	if err != nil {
		t.Fatalf("Add product 2 failed: %v", err)
	}

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Verify after adding products
	getCartQuery := query.GetCartQuery{CustomerID: customerID}
	response := queryHandler.GetCart(getCartQuery)

	if len(response.Items) != 2 {
		t.Errorf("Expected 2 items after adding, got %d", len(response.Items))
	}

	if response.Total != 200.0 {
		t.Errorf("Expected total 200.0 after adding, got %f", response.Total)
	}

	if response.ItemCount != 3 {
		t.Errorf("Expected item count 3 after adding, got %d", response.ItemCount)
	}

	// 3. Remove one product
	removeCmd := command.RemoveProductFromCartCommand{
		CustomerID: customerID,
		ProductID:  "prod-1",
	}
	err = commandHandler.RemoveProductFromCart(ctx, removeCmd)
	if err != nil {
		t.Fatalf("Remove product failed: %v", err)
	}

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Verify after removing product
	response = queryHandler.GetCart(getCartQuery)

	if len(response.Items) != 1 {
		t.Errorf("Expected 1 item after removing, got %d", len(response.Items))
	}

	if response.Items[0].ProductID != "prod-2" {
		t.Errorf("Expected remaining product 'prod-2', got %s", response.Items[0].ProductID)
	}

	if response.Total != 100.0 {
		t.Errorf("Expected total 100.0 after removing, got %f", response.Total)
	}

	// 4. Clear cart
	clearCmd := command.ClearCartCommand{
		CustomerID: customerID,
	}
	err = commandHandler.ClearCart(ctx, clearCmd)
	if err != nil {
		t.Fatalf("Clear cart failed: %v", err)
	}

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Verify after clearing
	response = queryHandler.GetCart(getCartQuery)

	if len(response.Items) != 0 {
		t.Errorf("Expected empty cart after clearing, got %d items", len(response.Items))
	}

	if response.Total != 0 {
		t.Errorf("Expected total 0 after clearing, got %f", response.Total)
	}

	if !response.IsEmpty {
		t.Error("Cart should be empty after clearing")
	}
}

func TestCQRSFlow_MultipleCustomers(t *testing.T) {
	// Setup
	commandHandler, queryHandler, _, cleanup := setupCQRSSystem()
	defer cleanup()

	ctx := context.Background()

	// Add products for customer 1
	addCmd1 := command.AddProductToCartCommand{
		CustomerID:  "customer-1",
		ProductID:   "prod-1",
		ProductName: "Product 1",
		Quantity:    1,
		Price:       50.0,
	}
	commandHandler.AddProductToCart(ctx, addCmd1)

	// Add products for customer 2
	addCmd2 := command.AddProductToCartCommand{
		CustomerID:  "customer-2",
		ProductID:   "prod-2",
		ProductName: "Product 2",
		Quantity:    2,
		Price:       75.0,
	}
	commandHandler.AddProductToCart(ctx, addCmd2)

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// Query customer 1 cart
	cart1Response := queryHandler.GetCart(query.GetCartQuery{CustomerID: "customer-1"})
	if len(cart1Response.Items) != 1 {
		t.Errorf("Customer 1: Expected 1 item, got %d", len(cart1Response.Items))
	}
	if cart1Response.Total != 50.0 {
		t.Errorf("Customer 1: Expected total 50.0, got %f", cart1Response.Total)
	}

	// Query customer 2 cart
	cart2Response := queryHandler.GetCart(query.GetCartQuery{CustomerID: "customer-2"})
	if len(cart2Response.Items) != 1 {
		t.Errorf("Customer 2: Expected 1 item, got %d", len(cart2Response.Items))
	}
	if cart2Response.Total != 150.0 {
		t.Errorf("Customer 2: Expected total 150.0, got %f", cart2Response.Total)
	}

	// Query active carts count
	activeResponse := queryHandler.GetActiveCartsCount()
	if activeResponse.Count != 2 {
		t.Errorf("Expected 2 active carts, got %d", activeResponse.Count)
	}
}

func TestCQRSFlow_EventualConsistency(t *testing.T) {
	// Setup
	commandHandler, queryHandler, eventBus, cleanup := setupCQRSSystem()
	defer cleanup()

	ctx := context.Background()
	customerID := "consistency-test-customer"

	// Collect events to verify they're processed
	eventCollector := testhelpers.NewEventCollector()
	eventBus.Subscribe("cart.ProductAddedToCart", eventCollector.Handler)

	// Execute command
	addCmd := testhelpers.NewTestAddProductCommand()
	addCmd.CustomerID = customerID

	err := commandHandler.AddProductToCart(ctx, addCmd)
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	// Verify event was published (immediate)
	testhelpers.WaitForEvents(t, eventCollector, 1, 100*time.Millisecond)

	// Wait for projection to process event
	time.Sleep(50 * time.Millisecond)

	// Verify eventual consistency - query should reflect command
	response := queryHandler.GetCart(query.GetCartQuery{CustomerID: customerID})
	if len(response.Items) != 1 {
		t.Errorf("Eventual consistency failed: Expected 1 item, got %d", len(response.Items))
	}
}

func TestCQRSFlow_ErrorHandling(t *testing.T) {
	// Setup
	commandHandler, queryHandler, _, cleanup := setupCQRSSystem()
	defer cleanup()

	ctx := context.Background()

	// Test invalid command
	invalidCmd := command.AddProductToCartCommand{
		CustomerID:  "", // Invalid - empty
		ProductID:   "prod-1",
		ProductName: "Product",
		Quantity:    1,
		Price:       50.0,
	}

	err := commandHandler.AddProductToCart(ctx, invalidCmd)
	if err == nil {
		t.Error("Expected validation error for invalid command")
	}

	// Query should still work and return empty cart
	response := queryHandler.GetCart(query.GetCartQuery{CustomerID: "test-customer"})
	if response == nil {
		t.Fatal("Query should always return a response")
	}

	if !response.IsEmpty {
		t.Error("Cart should be empty when no valid commands were processed")
	}
}
