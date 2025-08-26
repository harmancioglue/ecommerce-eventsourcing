package eventstore

import (
	"context"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

type EventStore interface {
	SaveEvent(ctx context.Context, event domain.Event) error
	GetEventsByAggregate(ctx context.Context, aggregateID domain.AggregateID) ([]domain.Event, error)
}
