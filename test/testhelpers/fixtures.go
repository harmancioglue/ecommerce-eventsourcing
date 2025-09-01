package testhelpers

import (
	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

// Test Commands
func NewTestAddProductCommand() command.AddProductToCartCommand {
	return command.AddProductToCartCommand{
		CustomerID:  "test-customer-123",
		ProductID:   "test-product-456",
		ProductName: "Test Laptop",
		Quantity:    1,
		Price:       999.99,
	}
}

func NewTestRemoveProductCommand() command.RemoveProductFromCartCommand {
	return command.RemoveProductFromCartCommand{
		CustomerID: "test-customer-123",
		ProductID:  "test-product-456",
	}
}

func NewTestClearCartCommand() command.ClearCartCommand {
	return command.ClearCartCommand{
		CustomerID: "test-customer-123",
	}
}

// Test Domain Objects
func NewTestCart() *domain.Cart {
	return domain.NewCart(shareddomain.AggregateID("test-customer-123"))
}

func NewTestCartWithItems() *domain.Cart {
	cart := NewTestCart()
	cart.AddProduct("test-product-1", "Test Product 1", 2, 50.0)
	cart.AddProduct("test-product-2", "Test Product 2", 1, 100.0)
	return cart
}

// Test Events
func NewTestProductAddedEvent() (*shareddomain.BaseEvent, error) {
	eventData := domain.ProductAddedToCartEventData{
		ProductID:   "test-product-456",
		ProductName: "Test Laptop",
		Quantity:    1,
		Price:       999.99,
	}

	return shareddomain.NewBaseEvent(
		shareddomain.AggregateID("test-customer-123"),
		domain.ProductAddedToCartEventType,
		eventData,
	)
}

func NewTestProductRemovedEvent() (*shareddomain.BaseEvent, error) {
	eventData := domain.ProductRemovedFromCartEventData{
		ProductID: "test-product-456",
	}

	return shareddomain.NewBaseEvent(
		shareddomain.AggregateID("test-customer-123"),
		domain.ProductRemovedFromCartEventType,
		eventData,
	)
}

func NewTestCartClearedEvent() (*shareddomain.BaseEvent, error) {
	eventData := domain.CartClearedEventData{
		Reason: "Test cleanup",
	}

	return shareddomain.NewBaseEvent(
		shareddomain.AggregateID("test-customer-123"),
		domain.CartClearedEventType,
		eventData,
	)
}
