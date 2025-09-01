package testhelpers

import (
	"context"
	"testing"

	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventstore"
)

// NewTestEventStore creates an in-memory event store for testing
func NewTestEventStore() eventstore.EventStore {
	return eventstore.NewInMemoryEventStore()
}

// SeedEventStore adds test events to event store
func SeedEventStore(t *testing.T, es eventstore.EventStore, events []shareddomain.Event) {
	ctx := context.Background()
	for _, event := range events {
		err := es.SaveEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to seed event store: %v", err)
		}
	}
}

// AssertEventCount checks the number of events for an aggregate
func AssertEventCount(t *testing.T, es eventstore.EventStore, aggregateID shareddomain.AggregateID, expectedCount int) {
	ctx := context.Background()
	events, err := es.GetEventsByAggregate(ctx, aggregateID)
	if err != nil {
		t.Fatalf("Failed to get events: %v", err)
	}

	if len(events) != expectedCount {
		t.Errorf("Expected %d events, got %d", expectedCount, len(events))
	}
}

// AssertEventType checks if the last event is of expected type
func AssertLastEventType(t *testing.T, es eventstore.EventStore, aggregateID shareddomain.AggregateID, expectedType shareddomain.EventType) {
	ctx := context.Background()
	events, err := es.GetEventsByAggregate(ctx, aggregateID)
	if err != nil {
		t.Fatalf("Failed to get events: %v", err)
	}

	if len(events) == 0 {
		t.Fatal("No events found")
	}

	lastEvent := events[len(events)-1]
	if lastEvent.GetEventType() != expectedType {
		t.Errorf("Expected event type %s, got %s", expectedType, lastEvent.GetEventType())
	}
}
