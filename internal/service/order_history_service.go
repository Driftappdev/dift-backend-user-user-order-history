package service

import (
	"context"
	"time"

	reward "dift_userinfo_go/user-order-history/internal/interface/redpanda"
	repo "dift_userinfo_go/user-order-history/internal/interface/repository"
	serviceport "dift_userinfo_go/user-order-history/internal/interface/service/order"
	"dift_userinfo_go/user-order-history/internal/model"
)

type OrderCommandService struct {
	repo   repo.OrderRepository
	reward reward.RewardProducerPort
}

var _ serviceport.CommandService = (*OrderCommandService)(nil)

func NewOrderCommandService(
	repo repo.OrderRepository,
	reward reward.RewardProducerPort,
) *OrderCommandService {
	return &OrderCommandService{repo: repo, reward: reward}
}

func (s *OrderCommandService) HandleOrderEvent(
	ctx context.Context,
	order model.OrderHistory,
) error {
	now := time.Now().UTC()
	if order.CreatedAt.IsZero() {
		order.CreatedAt = now
	}
	order.UpdatedAt = now

	if err := s.repo.Save(ctx, order); err != nil {
		return err
	}

	event := model.RewardEvent{
		UserID:      order.UserID,
		OrderID:     order.OrderID,
		ServiceType: order.ServiceType,
		Amount:      order.Amount,
		RewardPoint: int64(order.Amount / 10),
		CreatedAt:   now,
	}

	return s.reward.SendReward(ctx, event)
}
