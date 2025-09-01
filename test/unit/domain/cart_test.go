package domain

import (
	"testing"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

func TestNewCart(t *testing.T) {
	customerID := shareddomain.AggregateID("test-customer-123")
	cart := domain.NewCart(customerID)

	if cart.CustomerID != customerID {
		t.Errorf("Expected CustomerID %s, got %s", customerID, cart.CustomerID)
	}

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

func TestCart_AddProduct(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	// Test adding first product
	err := cart.AddProduct("prod-1", "Product 1", 2, 50.0)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(cart.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(cart.Items))
	}

	if cart.Items[0].ProductID != "prod-1" {
		t.Errorf("Expected ProductID 'prod-1', got %s", cart.Items[0].ProductID)
	}

	if cart.Items[0].Quantity != 2 {
		t.Errorf("Expected quantity 2, got %d", cart.Items[0].Quantity)
	}

	if cart.Total != 100.0 {
		t.Errorf("Expected total 100.0, got %f", cart.Total)
	}

	if cart.GetItemCount() != 2 {
		t.Errorf("Expected item count 2, got %d", cart.GetItemCount())
	}
}

func TestCart_AddProduct_SameProduct(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	// Add same product twice
	cart.AddProduct("prod-1", "Product 1", 2, 50.0)
	err := cart.AddProduct("prod-1", "Product 1", 3, 50.0)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should have only one item with combined quantity
	if len(cart.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(cart.Items))
	}

	if cart.Items[0].Quantity != 5 {
		t.Errorf("Expected quantity 5, got %d", cart.Items[0].Quantity)
	}

	if cart.Total != 250.0 {
		t.Errorf("Expected total 250.0, got %f", cart.Total)
	}
}

func TestCart_AddProduct_InvalidQuantity(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	err := cart.AddProduct("prod-1", "Product 1", 0, 50.0)
	if err == nil {
		t.Error("Expected error for zero quantity")
	}

	err = cart.AddProduct("prod-1", "Product 1", -1, 50.0)
	if err == nil {
		t.Error("Expected error for negative quantity")
	}
}

func TestCart_AddProduct_InvalidPrice(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	err := cart.AddProduct("prod-1", "Product 1", 1, 0)
	if err == nil {
		t.Error("Expected error for zero price")
	}

	err = cart.AddProduct("prod-1", "Product 1", 1, -10.0)
	if err == nil {
		t.Error("Expected error for negative price")
	}
}

func TestCart_RemoveProduct(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	// Add some products first
	cart.AddProduct("prod-1", "Product 1", 2, 50.0)
	cart.AddProduct("prod-2", "Product 2", 1, 100.0)

	// Remove one product
	err := cart.RemoveProduct("prod-1")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(cart.Items) != 1 {
		t.Errorf("Expected 1 item remaining, got %d", len(cart.Items))
	}

	if cart.Items[0].ProductID != "prod-2" {
		t.Errorf("Expected remaining product 'prod-2', got %s", cart.Items[0].ProductID)
	}

	if cart.Total != 100.0 {
		t.Errorf("Expected total 100.0, got %f", cart.Total)
	}
}

func TestCart_RemoveProduct_NotFound(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	err := cart.RemoveProduct("non-existent")
	if err == nil {
		t.Error("Expected error for non-existent product")
	}
}

func TestCart_Clear(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	// Add some products
	cart.AddProduct("prod-1", "Product 1", 2, 50.0)
	cart.AddProduct("prod-2", "Product 2", 1, 100.0)

	// Clear cart
	cart.Clear()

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

func TestCart_GetItemCount(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	// Empty cart
	if cart.GetItemCount() != 0 {
		t.Errorf("Expected item count 0, got %d", cart.GetItemCount())
	}

	// Add products
	cart.AddProduct("prod-1", "Product 1", 3, 50.0)
	cart.AddProduct("prod-2", "Product 2", 2, 100.0)

	// Should count total quantity, not number of different products
	if cart.GetItemCount() != 5 {
		t.Errorf("Expected item count 5, got %d", cart.GetItemCount())
	}
}

func TestCart_IsEmpty(t *testing.T) {
	cart := domain.NewCart(shareddomain.AggregateID("test-customer"))

	if !cart.IsEmpty() {
		t.Error("New cart should be empty")
	}

	cart.AddProduct("prod-1", "Product 1", 1, 50.0)
	if cart.IsEmpty() {
		t.Error("Cart with items should not be empty")
	}

	cart.Clear()
	if !cart.IsEmpty() {
		t.Error("Cleared cart should be empty")
	}
}
