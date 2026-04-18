package service

import (
	"context"

	httpport "dift_userinfo_go/user-order-history/internal/interface/http"
	repo "dift_userinfo_go/user-order-history/internal/interface/repository"
	serviceport "dift_userinfo_go/user-order-history/internal/interface/service/order"
	"dift_userinfo_go/user-order-history/internal/model"
)

type OrderQueryService struct {
	repo repo.OrderRepository
}

var _ httpport.OrderQueryService = (*OrderQueryService)(nil)
var _ serviceport.QueryService = (*OrderQueryService)(nil)

func NewOrderQueryService(repo repo.OrderRepository) *OrderQueryService {
	return &OrderQueryService{repo: repo}
}

func (s *OrderQueryService) GetByUserID(
	ctx context.Context,
	userID string,
	limit int32,
	offset int32,
) ([]model.OrderHistory, error) {
	return s.repo.GetByUserID(ctx, userID, limit, offset)
}
