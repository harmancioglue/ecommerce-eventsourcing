package projection

import (
	"context"

	"harmancioglue/ecommerce-eventsourcing/internal/cart/query/readmodel"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

type CartProjection struct {
	eventStore    eventstore.EventStore
	cartReadModel *readmodel.CartReadModel
}

func NewCartProjection(eventStore eventstore.EventStore, cartReadModel *readmodel.CartReadModel) *CartProjection {
	return &CartProjection{
		eventStore:    eventStore,
		cartReadModel: cartReadModel,
	}
}

func (p *CartProjection) ProjectCustomerEvents(ctx context.Context, customerID shareddomain.AggregateID) error {
	events, err := p.eventStore.GetEventsByAggregate(ctx, customerID)
	if err != nil {
		return err
	}

	for _, event := range events {
		if err := p.applyEventToReadModel(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

func (p *CartProjection) applyEventToReadModel(ctx context.Context, event shareddomain.Event) error {
	switch event.GetEventType() {
	case "cart.ProductAddedToCart":
		return p.cartReadModel.HandleProductAdded(ctx, event)
	case "cart.ProductRemovedFromCart":
		return p.cartReadModel.HandleProductRemoved(ctx, event)
	case "cart.CartCleared":
		return p.cartReadModel.HandleCartCleared(ctx, event)
	default:
		return nil
	}
}

func (p *CartProjection) ProjectLatestEvent(ctx context.Context, customerID shareddomain.AggregateID) error {
	events, err := p.eventStore.GetEventsByAggregate(ctx, customerID)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		return nil
	}

	// Projection for last event
	lastEvent := events[len(events)-1]
	return p.applyEventToReadModel(ctx, lastEvent)
}

// Event Bus Handler Functions (EventBus compatible signatures)
func (p *CartProjection) HandleProductAddedEvent(ctx context.Context, event shareddomain.Event) error {
	return p.cartReadModel.HandleProductAdded(ctx, event)
}

func (p *CartProjection) HandleProductRemovedEvent(ctx context.Context, event shareddomain.Event) error {
	return p.cartReadModel.HandleProductRemoved(ctx, event)
}

func (p *CartProjection) HandleCartClearedEvent(ctx context.Context, event shareddomain.Event) error {
	return p.cartReadModel.HandleCartCleared(ctx, event)
}
