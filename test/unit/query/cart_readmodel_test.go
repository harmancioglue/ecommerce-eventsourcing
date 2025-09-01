package query

import (
	"context"
	"testing"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	"harmancioglue/ecommerce-eventsourcing/test/testhelpers"
)

func TestCartReadModel_HandleProductAdded(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Create test event
	event, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}

	// Execute
	err = readModel.HandleProductAdded(ctx, event)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify
	cart := readModel.GetCart("test-customer-123")
	if cart == nil {
		t.Fatal("Cart not found")
	}

	if len(cart.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(cart.Items))
	}

	item := cart.Items[0]
	if item.ProductID != "test-product-456" {
		t.Errorf("Expected ProductID 'test-product-456', got %s", item.ProductID)
	}

	if item.Quantity != 1 {
		t.Errorf("Expected quantity 1, got %d", item.Quantity)
	}

	if cart.Total != 999.99 {
		t.Errorf("Expected total 999.99, got %f", cart.Total)
	}

	if cart.GetItemCount() != 1 {
		t.Errorf("Expected item count 1, got %d", cart.GetItemCount())
	}
}

func TestCartReadModel_HandleProductAdded_SameProduct(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Create test event
	event, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}

	// Execute - add same product twice
	readModel.HandleProductAdded(ctx, event)
	err = readModel.HandleProductAdded(ctx, event)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify
	cart := readModel.GetCart("test-customer-123")
	if len(cart.Items) != 1 {
		t.Errorf("Expected 1 unique item, got %d", len(cart.Items))
	}

	item := cart.Items[0]
	if item.Quantity != 2 {
		t.Errorf("Expected quantity 2 (aggregated), got %d", item.Quantity)
	}

	if cart.Total != 1999.98 {
		t.Errorf("Expected total 1999.98, got %f", cart.Total)
	}
}

func TestCartReadModel_HandleProductRemoved(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Add a product first
	addEvent, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create add event: %v", err)
	}
	readModel.HandleProductAdded(ctx, addEvent)

	// Create remove event
	removeEvent, err := testhelpers.NewTestProductRemovedEvent()
	if err != nil {
		t.Fatalf("Failed to create remove event: %v", err)
	}

	// Execute
	err = readModel.HandleProductRemoved(ctx, removeEvent)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify
	cart := readModel.GetCart("test-customer-123")
	if len(cart.Items) != 0 {
		t.Errorf("Expected empty cart, got %d items", len(cart.Items))
	}

	if cart.Total != 0 {
		t.Errorf("Expected total 0, got %f", cart.Total)
	}

	if !cart.IsEmpty() {
		t.Error("Expected cart to be empty")
	}
}

func TestCartReadModel_HandleProductRemoved_NonExistentCart(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Create remove event for non-existent cart
	removeEvent, err := testhelpers.NewTestProductRemovedEvent()
	if err != nil {
		t.Fatalf("Failed to create remove event: %v", err)
	}

	// Execute (should not fail)
	err = readModel.HandleProductRemoved(ctx, removeEvent)
	if err != nil {
		t.Fatalf("Should handle non-existent cart gracefully: %v", err)
	}
}

func TestCartReadModel_HandleCartCleared(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Add some products first
	addEvent, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create add event: %v", err)
	}
	readModel.HandleProductAdded(ctx, addEvent)
	readModel.HandleProductAdded(ctx, addEvent) // Add twice

	// Create clear event
	clearEvent, err := testhelpers.NewTestCartClearedEvent()
	if err != nil {
		t.Fatalf("Failed to create clear event: %v", err)
	}

	// Execute
	err = readModel.HandleCartCleared(ctx, clearEvent)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify
	cart := readModel.GetCart("test-customer-123")
	if len(cart.Items) != 0 {
		t.Errorf("Expected empty cart, got %d items", len(cart.Items))
	}

	if cart.Total != 0 {
		t.Errorf("Expected total 0, got %f", cart.Total)
	}

	if !cart.IsEmpty() {
		t.Error("Expected cart to be empty")
	}
}

func TestCartReadModel_GetCart_NonExistent(t *testing.T) {
	readModel := readmodel.NewCartReadModel()

	// Get non-existent cart
	cart := readModel.GetCart("non-existent-customer")
	if cart == nil {
		t.Fatal("Should return empty cart, not nil")
	}

	if !cart.IsEmpty() {
		t.Error("Non-existent cart should be empty")
	}

	if string(cart.CustomerID) != "non-existent-customer" {
		t.Errorf("Expected CustomerID 'non-existent-customer', got %s", cart.CustomerID)
	}
}

func TestCartReadModel_GetActiveCartsCount(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	// Initially no active carts
	count := readModel.GetActiveCartsCount()
	if count != 0 {
		t.Errorf("Expected 0 active carts, got %d", count)
	}

	// Add product to create active cart
	event, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}
	readModel.HandleProductAdded(ctx, event)

	count = readModel.GetActiveCartsCount()
	if count != 1 {
		t.Errorf("Expected 1 active cart, got %d", count)
	}

	// Clear cart - should become inactive
	clearEvent, err := testhelpers.NewTestCartClearedEvent()
	if err != nil {
		t.Fatalf("Failed to create clear event: %v", err)
	}
	readModel.HandleCartCleared(ctx, clearEvent)

	count = readModel.GetActiveCartsCount()
	if count != 0 {
		t.Errorf("Expected 0 active carts after clear, got %d", count)
	}
}

func TestCartReadModel_ConcurrentAccess(t *testing.T) {
	// Setup
	readModel := readmodel.NewCartReadModel()
	ctx := context.Background()

	event, err := testhelpers.NewTestProductAddedEvent()
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}

	// Test concurrent read/write operations
	done := make(chan bool, 2)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			readModel.HandleProductAdded(ctx, event)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			readModel.GetCart("test-customer-123")
			readModel.GetActiveCartsCount()
		}
		done <- true
	}()

	// Wait for both goroutines
	<-done
	<-done

	// Verify final state
	cart := readModel.GetCart("test-customer-123")
	if cart.GetItemCount() != 100 {
		t.Errorf("Expected 100 items (concurrent adds), got %d", cart.GetItemCount())
	}
}
