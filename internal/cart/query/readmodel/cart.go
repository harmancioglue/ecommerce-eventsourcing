package readmodel

import (
	"context"
	"encoding/json"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"sync"
	"time"
)

type CartReadModel struct {
	carts map[string]*domain.Cart
	mutex sync.RWMutex
}

func NewCartReadModel() *CartReadModel {
	return &CartReadModel{
		carts: make(map[string]*domain.Cart),
	}
}

// Event Handler: ProductAddedToCart
func (rm *CartReadModel) HandleProductAdded(ctx context.Context, event shareddomain.Event) error {
	var eventData domain.ProductAddedToCartEventData
	if err := json.Unmarshal(event.GetData(), &eventData); err != nil {
		return err
	}

	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	customerID := string(event.GetAggregateID())
	cart, exists := rm.carts[customerID]
	if !exists {
		cart = domain.NewCart(event.GetAggregateID())
		rm.carts[customerID] = cart
	}

	err := cart.AddProduct(eventData.ProductID, eventData.ProductName, eventData.Quantity, eventData.Price)
	return err
}

func (rm *CartReadModel) HandleProductRemoved(ctx context.Context, event shareddomain.Event) error {
	var eventData domain.ProductRemovedFromCartEventData
	if err := json.Unmarshal(event.GetData(), &eventData); err != nil {
		return err
	}

	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	customerID := string(event.GetAggregateID())
	cart, exists := rm.carts[customerID]
	if !exists {
		return nil
	}

	return cart.RemoveProduct(eventData.ProductID)
}

// Event Handler: CartCleared
func (rm *CartReadModel) HandleCartCleared(ctx context.Context, event shareddomain.Event) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	customerID := string(event.GetAggregateID())
	cart, exists := rm.carts[customerID]
	if !exists {
		return nil
	}

	cart.Clear()
	return nil
}

// Query Methods
func (rm *CartReadModel) GetCart(customerID string) *domain.Cart {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	cart, exists := rm.carts[customerID]
	if !exists {
		return domain.NewCart(shareddomain.AggregateID(customerID))
	}

	return cart
}

func (rm *CartReadModel) GetActiveCartsCount() int {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	count := 0
	for _, cart := range rm.carts {
		if !cart.IsEmpty() {
			count++
		}
	}
	return count
}

func (rm *CartReadModel) GetCartsByDateRange(startDate, endDate time.Time) []*domain.Cart {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	var result []*domain.Cart
	for _, cart := range rm.carts {
		if cart.UpdatedAt.After(startDate) && cart.UpdatedAt.Before(endDate) {
			result = append(result, cart)
		}
	}
	return result
}
