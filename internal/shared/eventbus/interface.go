package eventbus

import (
	"context"
	shareddomain "harmancioglue/ecommerce-eventsourcing/internal/shared/domain"
)

type EventHandler func(ctx context.Context, event shareddomain.Event) error

type EventBus interface {
	Subscribe(eventType shareddomain.EventType, handler EventHandler) error
	Publish(ctx context.Context, event shareddomain.Event) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}
