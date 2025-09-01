package command

import (
	"context"
	"testing"
	"time"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/command"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"harmancioglue/ecommerce-eventsourcing/test/testhelpers"
)

func TestCartCommandHandler_AddProductToCart_Success(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	eventCollector := testhelpers.NewEventCollector()

	// Start event bus and subscribe collector
	ctx := context.Background()
	eventBus.Start(ctx)
	eventBus.Subscribe(domain.ProductAddedToCartEventType, eventCollector.Handler)

	handler := command.NewCartCommandHandler(eventStore, eventBus)
	cmd := testhelpers.NewTestAddProductCommand()

	// Execute
	err := handler.AddProductToCart(ctx, cmd)

	// Verify
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Check EventStore
	customerID := shareddomain.AggregateID(cmd.CustomerID)
	testhelpers.AssertEventCount(t, eventStore, customerID, 1)
	testhelpers.AssertLastEventType(t, eventStore, customerID, domain.ProductAddedToCartEventType)

	// Check EventBus
	testhelpers.WaitForEvents(t, eventCollector, 1, 100*time.Millisecond)
	testhelpers.AssertEventTypeReceived(t, eventCollector, domain.ProductAddedToCartEventType)
}

func TestCartCommandHandler_AddProductToCart_ValidationErrors(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	handler := command.NewCartCommandHandler(eventStore, eventBus)
	ctx := context.Background()

	// Test cases
	testCases := []struct {
		name    string
		command command.AddProductToCartCommand
	}{
		{
			name: "Empty CustomerID",
			command: command.AddProductToCartCommand{
				CustomerID:  "",
				ProductID:   "prod-1",
				ProductName: "Product 1",
				Quantity:    1,
				Price:       50.0,
			},
		},
		{
			name: "Empty ProductID",
			command: command.AddProductToCartCommand{
				CustomerID:  "customer-1",
				ProductID:   "",
				ProductName: "Product 1",
				Quantity:    1,
				Price:       50.0,
			},
		},
		{
			name: "Zero Quantity",
			command: command.AddProductToCartCommand{
				CustomerID:  "customer-1",
				ProductID:   "prod-1",
				ProductName: "Product 1",
				Quantity:    0,
				Price:       50.0,
			},
		},
		{
			name: "Negative Quantity",
			command: command.AddProductToCartCommand{
				CustomerID:  "customer-1",
				ProductID:   "prod-1",
				ProductName: "Product 1",
				Quantity:    -1,
				Price:       50.0,
			},
		},
		{
			name: "Zero Price",
			command: command.AddProductToCartCommand{
				CustomerID:  "customer-1",
				ProductID:   "prod-1",
				ProductName: "Product 1",
				Quantity:    1,
				Price:       0,
			},
		},
		{
			name: "Negative Price",
			command: command.AddProductToCartCommand{
				CustomerID:  "customer-1",
				ProductID:   "prod-1",
				ProductName: "Product 1",
				Quantity:    1,
				Price:       -50.0,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := handler.AddProductToCart(ctx, tc.command)
			if err == nil {
				t.Errorf("Expected validation error for %s", tc.name)
			}
		})
	}
}

func TestCartCommandHandler_RemoveProductFromCart_Success(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	eventCollector := testhelpers.NewEventCollector()

	ctx := context.Background()
	eventBus.Start(ctx)
	eventBus.Subscribe(domain.ProductRemovedFromCartEventType, eventCollector.Handler)

	handler := command.NewCartCommandHandler(eventStore, eventBus)
	cmd := testhelpers.NewTestRemoveProductCommand()

	// Execute
	err := handler.RemoveProductFromCart(ctx, cmd)

	// Verify
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Check EventStore
	customerID := shareddomain.AggregateID(cmd.CustomerID)
	testhelpers.AssertEventCount(t, eventStore, customerID, 1)
	testhelpers.AssertLastEventType(t, eventStore, customerID, domain.ProductRemovedFromCartEventType)

	// Check EventBus
	testhelpers.WaitForEvents(t, eventCollector, 1, 100*time.Millisecond)
	testhelpers.AssertEventTypeReceived(t, eventCollector, domain.ProductRemovedFromCartEventType)
}

func TestCartCommandHandler_RemoveProductFromCart_ValidationErrors(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	handler := command.NewCartCommandHandler(eventStore, eventBus)
	ctx := context.Background()

	// Test cases
	testCases := []struct {
		name    string
		command command.RemoveProductFromCartCommand
	}{
		{
			name: "Empty CustomerID",
			command: command.RemoveProductFromCartCommand{
				CustomerID: "",
				ProductID:  "prod-1",
			},
		},
		{
			name: "Empty ProductID",
			command: command.RemoveProductFromCartCommand{
				CustomerID: "customer-1",
				ProductID:  "",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := handler.RemoveProductFromCart(ctx, tc.command)
			if err == nil {
				t.Errorf("Expected validation error for %s", tc.name)
			}
		})
	}
}

func TestCartCommandHandler_ClearCart_Success(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	eventCollector := testhelpers.NewEventCollector()

	ctx := context.Background()
	eventBus.Start(ctx)
	eventBus.Subscribe(domain.CartClearedEventType, eventCollector.Handler)

	handler := command.NewCartCommandHandler(eventStore, eventBus)
	cmd := testhelpers.NewTestClearCartCommand()

	// Execute
	err := handler.ClearCart(ctx, cmd)

	// Verify
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Check EventStore
	customerID := shareddomain.AggregateID(cmd.CustomerID)
	testhelpers.AssertEventCount(t, eventStore, customerID, 1)
	testhelpers.AssertLastEventType(t, eventStore, customerID, domain.CartClearedEventType)

	// Check EventBus
	testhelpers.WaitForEvents(t, eventCollector, 1, 100*time.Millisecond)
	testhelpers.AssertEventTypeReceived(t, eventCollector, domain.CartClearedEventType)
}

func TestCartCommandHandler_ClearCart_ValidationError(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()
	handler := command.NewCartCommandHandler(eventStore, eventBus)
	ctx := context.Background()

	// Test empty customer ID
	cmd := command.ClearCartCommand{
		CustomerID: "",
	}

	err := handler.ClearCart(ctx, cmd)
	if err == nil {
		t.Error("Expected validation error for empty CustomerID")
	}
}

func TestCartCommandHandler_MultipleCommands_EventOrder(t *testing.T) {
	// Setup
	eventStore := testhelpers.NewTestEventStore()
	eventBus := testhelpers.NewTestEventBus()

	ctx := context.Background()
	eventBus.Start(ctx) // Start EventBus
	defer eventBus.Stop(ctx)

	handler := command.NewCartCommandHandler(eventStore, eventBus)

	customerID := "test-customer-123"

	// Execute sequence of commands
	addCmd := command.AddProductToCartCommand{
		CustomerID:  customerID,
		ProductID:   "prod-1",
		ProductName: "Product 1",
		Quantity:    2,
		Price:       50.0,
	}

	removeCmd := command.RemoveProductFromCartCommand{
		CustomerID: customerID,
		ProductID:  "prod-1",
	}

	clearCmd := command.ClearCartCommand{
		CustomerID: customerID,
	}

	// Execute commands
	err := handler.AddProductToCart(ctx, addCmd)
	if err != nil {
		t.Fatalf("Add product error: %v", err)
	}

	err = handler.RemoveProductFromCart(ctx, removeCmd)
	if err != nil {
		t.Fatalf("Remove product error: %v", err)
	}

	err = handler.ClearCart(ctx, clearCmd)
	if err != nil {
		t.Fatalf("Clear cart error: %v", err)
	}

	// Verify event sequence in EventStore
	aggregateID := shareddomain.AggregateID(customerID)
	events, err := eventStore.GetEventsByAggregate(ctx, aggregateID)
	if err != nil {
		t.Fatalf("Failed to get events: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("Expected 3 events, got %d", len(events))
	}

	// Verify event order
	expectedTypes := []shareddomain.EventType{
		domain.ProductAddedToCartEventType,
		domain.ProductRemovedFromCartEventType,
		domain.CartClearedEventType,
	}

	for i, expectedType := range expectedTypes {
		if events[i].GetEventType() != expectedType {
			t.Errorf("Event %d: expected type %s, got %s", i, expectedType, events[i].GetEventType())
		}
	}
}
