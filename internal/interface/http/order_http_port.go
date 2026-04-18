package http

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/model"
)

// OrderQueryService ??? port ?????? query order history
type OrderQueryService interface {
	GetByUserID(
		ctx context.Context,
		userID string,
		limit int32,
		offset int32,
	) ([]model.OrderHistory, error)
}
