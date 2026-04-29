package kafka

import (
	"context"
	"dift_userinfo_go/user-order-history/internal/model"
)

type OrderConsumerPort interface {
	HandleOrderEvent(ctx context.Context, order model.OrderHistory) error
}
