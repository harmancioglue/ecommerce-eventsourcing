package testhelpers

import (
	"context"
	"sync"
	"testing"
	"time"

	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"harmancioglue/ecommerce-eventsourcing/internal/shared/eventbus"
)

// NewTestEventBus creates an in-memory event bus for testing
func NewTestEventBus() eventbus.EventBus {
	return eventbus.NewInMemoryEventBus()
}

// EventCollector collects events for testing
type EventCollector struct {
	Events []shareddomain.Event
	mu     sync.Mutex
}

func NewEventCollector() *EventCollector {
	return &EventCollector{
		Events: make([]shareddomain.Event, 0),
	}
}

func (ec *EventCollector) Handler(ctx context.Context, event shareddomain.Event) error {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	ec.Events = append(ec.Events, event)
	return nil
}

func (ec *EventCollector) GetEvents() []shareddomain.Event {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	// Return copy
	events := make([]shareddomain.Event, len(ec.Events))
	copy(events, ec.Events)
	return events
}

func (ec *EventCollector) GetEventCount() int {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	return len(ec.Events)
}

func (ec *EventCollector) Clear() {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	ec.Events = ec.Events[:0]
}

// WaitForEvents waits for expected number of events with timeout
func WaitForEvents(t *testing.T, collector *EventCollector, expectedCount int, timeout time.Duration) {
	start := time.Now()
	for time.Since(start) < timeout {
		if collector.GetEventCount() >= expectedCount {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Errorf("Timeout waiting for events. Expected %d, got %d", expectedCount, collector.GetEventCount())
}

// AssertEventTypeReceived checks if event type was received
func AssertEventTypeReceived(t *testing.T, collector *EventCollector, expectedType shareddomain.EventType) {
	events := collector.GetEvents()
	for _, event := range events {
		if event.GetEventType() == expectedType {
			return // Found it
		}
	}

	t.Errorf("Expected event type %s was not received", expectedType)
}
