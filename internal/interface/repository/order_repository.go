package repository

import (
	"context"
	"dift_userinfo_go/user-order-history/internal/model"
)

type OrderRepository interface {
	Save(ctx context.Context, order model.OrderHistory) error
	GetByUserID(ctx context.Context, userID string, limit int32, offset int32) ([]model.OrderHistory, error)
	CountByUserID(ctx context.Context, userID string) (int64, error)
}
