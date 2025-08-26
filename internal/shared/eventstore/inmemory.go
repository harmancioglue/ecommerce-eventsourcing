package eventstore

import (
	"context"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"sync"
)

type InMemoryEventStore struct {
	events map[domain.AggregateID][]domain.Event
	mtx    sync.RWMutex
}

func (i *InMemoryEventStore) SaveEvent(ctx context.Context, event domain.Event) error {
	i.mtx.Lock()
	defer i.mtx.Unlock()

	if _, ok := i.events[event.GetAggregateID()]; !ok {
		i.events[event.GetAggregateID()] = make([]domain.Event, 0)
	}

	i.events[event.GetAggregateID()] = append(i.events[event.GetAggregateID()], event)

	return nil
}

func (i *InMemoryEventStore) GetEventsByAggregate(ctx context.Context, aggregateID domain.AggregateID) ([]domain.Event, error) {
	i.mtx.RLock()
	defer i.mtx.RUnlock()

	if _, ok := i.events[aggregateID]; ok {
		return i.events[aggregateID], nil
	}

	return []domain.Event{}, nil
}

func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make(map[domain.AggregateID][]domain.Event),
	}
}
