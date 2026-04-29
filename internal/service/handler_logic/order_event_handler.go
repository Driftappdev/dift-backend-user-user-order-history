package handler_logic

import (
	"context"
	"errors"

	"dift_userinfo_go/user-order-history/internal/dto"
	eventport "dift_userinfo_go/user-order-history/internal/interface/event_consumer"
	serviceport "dift_userinfo_go/user-order-history/internal/interface/service/order"
)

type OrderEventHandler struct {
	command serviceport.CommandService
}

var _ eventport.OrderEventConsumer = (*OrderEventHandler)(nil)

func NewOrderEventHandler(command serviceport.CommandService) *OrderEventHandler {
	return &OrderEventHandler{command: command}
}

func (h *OrderEventHandler) Handle(ctx context.Context, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("payload is empty")
	}

	order, err := dto.OrderFromPayload(payload)
	if err != nil {
		return err
	}

	return h.command.HandleOrderEvent(ctx, order)
}
