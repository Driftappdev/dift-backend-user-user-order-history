package order

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/model"
)

type QueryService interface {
	GetByUserID(ctx context.Context, userID string, limit int32, offset int32) ([]model.OrderHistory, error)
}
