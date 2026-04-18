package event_consumer

import "context"

type OrderEventConsumer interface {
	Handle(ctx context.Context, payload []byte) error
}
