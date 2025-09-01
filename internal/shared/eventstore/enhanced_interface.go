package eventstore

import (
	"context"
	"time"

	"harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

// EnhancedEventStore extends the basic EventStore interface with advanced features
// This interface provides additional methods for analytics, monitoring, and advanced queries
type EnhancedEventStore interface {
	EventStore // Embed basic interface

	// Advanced query methods
	GetEventsByAggregateFromVersion(ctx context.Context, aggregateID domain.AggregateID, fromVersion int) ([]domain.Event, error)
	GetEventsByDateRange(ctx context.Context, from, to time.Time) ([]domain.Event, error)
	GetEventsByType(ctx context.Context, eventType domain.EventType) ([]domain.Event, error)

	// Analytics methods
	GetEventCount(ctx context.Context) (int64, error)
	GetEventCountByType(ctx context.Context, eventType domain.EventType) (int64, error)
	GetEventCountByAggregate(ctx context.Context, aggregateID domain.AggregateID) (int64, error)

	// Health and maintenance
	Close()
	HealthCheck(ctx context.Context) error
}

// Ensure our implementations satisfy the enhanced interface
var _ EnhancedEventStore = (*PostgreSQLEventStore)(nil)
var _ EnhancedEventStore = (*EnhancedInMemoryEventStore)(nil)

// EnhancedInMemoryEventStore wraps InMemoryEventStore with additional methods
type EnhancedInMemoryEventStore struct {
	*InMemoryEventStore
}

// NewEnhancedInMemoryEventStore creates an enhanced in-memory event store
func NewEnhancedInMemoryEventStore() *EnhancedInMemoryEventStore {
	return &EnhancedInMemoryEventStore{
		InMemoryEventStore: NewInMemoryEventStore(),
	}
}

// GetEventsByAggregateFromVersion for in-memory implementation
func (es *EnhancedInMemoryEventStore) GetEventsByAggregateFromVersion(ctx context.Context, aggregateID domain.AggregateID, fromVersion int) ([]domain.Event, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	allEvents, exists := es.InMemoryEventStore.events[aggregateID]
	if !exists {
		return []domain.Event{}, nil
	}

	var filteredEvents []domain.Event
	for _, event := range allEvents {
		if event.GetVersion() >= fromVersion {
			filteredEvents = append(filteredEvents, event)
		}
	}

	return filteredEvents, nil
}

// GetEventsByDateRange for in-memory implementation
func (es *EnhancedInMemoryEventStore) GetEventsByDateRange(ctx context.Context, from, to time.Time) ([]domain.Event, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	var filteredEvents []domain.Event
	for _, eventList := range es.InMemoryEventStore.events {
		for _, event := range eventList {
			timestamp := event.GetTimestamp()
			if timestamp.After(from) && timestamp.Before(to) {
				filteredEvents = append(filteredEvents, event)
			}
		}
	}

	return filteredEvents, nil
}

// GetEventsByType for in-memory implementation
func (es *EnhancedInMemoryEventStore) GetEventsByType(ctx context.Context, eventType domain.EventType) ([]domain.Event, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	var filteredEvents []domain.Event
	for _, eventList := range es.InMemoryEventStore.events {
		for _, event := range eventList {
			if event.GetEventType() == eventType {
				filteredEvents = append(filteredEvents, event)
			}
		}
	}

	return filteredEvents, nil
}

// GetEventCount returns total number of events
func (es *EnhancedInMemoryEventStore) GetEventCount(ctx context.Context) (int64, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	var count int64
	for _, eventList := range es.InMemoryEventStore.events {
		count += int64(len(eventList))
	}

	return count, nil
}

// GetEventCountByType returns count of events by type
func (es *EnhancedInMemoryEventStore) GetEventCountByType(ctx context.Context, eventType domain.EventType) (int64, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	var count int64
	for _, eventList := range es.InMemoryEventStore.events {
		for _, event := range eventList {
			if event.GetEventType() == eventType {
				count++
			}
		}
	}

	return count, nil
}

// GetEventCountByAggregate returns count of events for specific aggregate
func (es *EnhancedInMemoryEventStore) GetEventCountByAggregate(ctx context.Context, aggregateID domain.AggregateID) (int64, error) {
	es.InMemoryEventStore.mtx.RLock()
	defer es.InMemoryEventStore.mtx.RUnlock()

	if eventList, exists := es.InMemoryEventStore.events[aggregateID]; exists {
		return int64(len(eventList)), nil
	}

	return 0, nil
}

// Close for in-memory implementation (no-op)
func (es *EnhancedInMemoryEventStore) Close() {
	// No resources to close for in-memory implementation
}

// HealthCheck for in-memory implementation
func (es *EnhancedInMemoryEventStore) HealthCheck(ctx context.Context) error {
	// Always healthy for in-memory implementation
	return nil
}
