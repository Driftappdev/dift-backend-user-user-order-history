package kafka

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/dto"
	port "dift_userinfo_go/user-order-history/internal/interface/kafka"
)

type OrderConsumer struct {
	service port.OrderConsumerPort
}

func NewOrderConsumer(service port.OrderConsumerPort) *OrderConsumer {
	return &OrderConsumer{service: service}
}

func (c *OrderConsumer) HandleMessage(
	ctx context.Context,
	payload []byte,
) error {
	order, err := dto.OrderFromPayload(payload)
	if err != nil {
		return err
	}
	return c.service.HandleOrderEvent(ctx, order)
}
