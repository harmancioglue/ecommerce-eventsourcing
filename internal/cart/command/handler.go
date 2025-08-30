package command

import (
	"context"
	"errors"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/projection"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

type CartCommandHandler struct {
	eventStore eventstore.EventStore
	projection *projection.CartProjection
}

type AddProductToCartCommand struct {
	CustomerID  string  `json:"customer_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

type RemoveProductFromCartCommand struct {
	CustomerID string `json:"customer_id"`
	ProductID  string `json:"product_id"`
}

type ClearCartCommand struct {
	CustomerID string `json:"customer_id"`
}

func (h *CartCommandHandler) AddProductToCart(ctx context.Context, cmd AddProductToCartCommand) error {
	if cmd.CustomerID == "" {
		return errors.New("customer ID is required")
	}
	if cmd.ProductID == "" {
		return errors.New("product ID is required")
	}
	if cmd.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}
	if cmd.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	eventData := domain.ProductAddedToCartEventData{
		ProductID:   cmd.ProductID,
		ProductName: cmd.ProductName,
		Quantity:    cmd.Quantity,
		Price:       cmd.Price,
	}

	baseEvent, err := shareddomain.NewBaseEvent(shareddomain.AggregateID(cmd.CustomerID), domain.ProductAddedToCartEventType, eventData)

	if err != nil {
		return err
	}

	// Save event to EventStore
	err = h.eventStore.SaveEvent(ctx, baseEvent)
	if err != nil {
		return err
	}

	// Project event to ReadModel
	return h.projection.ProjectLatestEvent(ctx, shareddomain.AggregateID(cmd.CustomerID))
}

func (h *CartCommandHandler) RemoveProductFromCart(ctx context.Context, cmd RemoveProductFromCartCommand) error {
	if cmd.CustomerID == "" {
		return errors.New("customer ID is required")
	}
	if cmd.ProductID == "" {
		return errors.New("product ID is required")
	}

	eventData := domain.ProductRemovedFromCartEventData{
		ProductID: cmd.ProductID,
	}

	event, err := shareddomain.NewBaseEvent(shareddomain.AggregateID(cmd.CustomerID), domain.ProductRemovedFromCartEventType, eventData)

	if err != nil {
		return err
	}

	// Save event to EventStore
	err = h.eventStore.SaveEvent(ctx, event)
	if err != nil {
		return err
	}

	// Project event to ReadModel
	return h.projection.ProjectLatestEvent(ctx, shareddomain.AggregateID(cmd.CustomerID))
}

func (h *CartCommandHandler) ClearCart(ctx context.Context, cmd ClearCartCommand) error {
	if cmd.CustomerID == "" {
		return errors.New("customer ID is required")
	}

	event, err := shareddomain.NewBaseEvent(shareddomain.AggregateID(cmd.CustomerID), domain.CartClearedEventType, nil)

	if err != nil {
		return err
	}

	// Save event to EventStore
	err = h.eventStore.SaveEvent(ctx, event)
	if err != nil {
		return err
	}

	// Project event to ReadModel
	return h.projection.ProjectLatestEvent(ctx, shareddomain.AggregateID(cmd.CustomerID))
}

func NewCartCommandHandler(eventStore eventstore.EventStore, projection *projection.CartProjection) *CartCommandHandler {
	return &CartCommandHandler{
		eventStore: eventStore,
		projection: projection,
	}
}
