package nats_consumer

import (
	"context"

	eventport "dift_userinfo_go/user-order-history/internal/interface/event_consumer"
)

type OrderEventConsumer struct {
	handler eventport.OrderEventConsumer
}

func NewOrderEventConsumer(handler eventport.OrderEventConsumer) *OrderEventConsumer {
	return &OrderEventConsumer{handler: handler}
}

func (c *OrderEventConsumer) Handle(ctx context.Context, _ []byte, payload []byte) error {
	return c.handler.Handle(ctx, payload)
}
