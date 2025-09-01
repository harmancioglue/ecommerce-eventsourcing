package eventbus

import (
	"context"
	"fmt"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
	"sync"
)

type InMemoryEventBus struct {
	handlers  map[shareddomain.EventType][]EventHandler
	eventChan chan shareddomain.Event
	mu        sync.RWMutex
	running   bool
	stopChan  chan struct{}
}

func (eb *InMemoryEventBus) Subscribe(eventType shareddomain.EventType, handler EventHandler) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
	return nil
}

func (eb *InMemoryEventBus) Publish(ctx context.Context, event shareddomain.Event) error {
	if !eb.running {
		return fmt.Errorf("event bus is not running")
	}

	select {
	case eb.eventChan <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("event bus channel is full")
	}
}

func (eb *InMemoryEventBus) Start(ctx context.Context) error {
	eb.mu.Lock()
	eb.running = true
	eb.mu.Unlock()

	go eb.processEvents()
	return nil
}

func (eb *InMemoryEventBus) Stop(ctx context.Context) error {
	eb.mu.Lock()
	eb.running = false
	eb.mu.Unlock()

	close(eb.stopChan)
	return nil
}

func (eb *InMemoryEventBus) processEvents() {
	for {
		select {
		case event := <-eb.eventChan:
			eb.handleEvent(event)
		case <-eb.stopChan:
			return
		}
	}
}

func (eb *InMemoryEventBus) handleEvent(event shareddomain.Event) {
	eb.mu.RLock()
	handlers, exists := eb.handlers[event.GetEventType()]
	eb.mu.RUnlock()

	if !exists {
		return // No handlers for this event type
	}

	ctx := context.Background()
	for _, handler := range handlers {
		// Run handlers asynchronously
		go func(h EventHandler) {
			if err := h(ctx, event); err != nil {
				// Log error (in production, use proper logger)
				fmt.Printf("Event handler error: %v\n", err)
			}
		}(handler)
	}
}

func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers:  make(map[shareddomain.EventType][]EventHandler),
		eventChan: make(chan shareddomain.Event, 100), // Buffer 100 events
		stopChan:  make(chan struct{}),
	}
}
