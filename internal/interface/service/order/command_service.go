package order

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/model"
)

type CommandService interface {
	HandleOrderEvent(ctx context.Context, order model.OrderHistory) error
}
