package dto

import (
	"dift_userinfo_go/user-order-history/internal/model"
	pb "dift_userinfo_go/user-order-history/proto/pb/reward_event"

	"google.golang.org/protobuf/proto"
)

func RewardToPayload(event model.RewardEvent) ([]byte, error) {
	e := &pb.RewardEvent{
		UserId:      event.UserID,
		OrderId:     event.OrderID,
		ServiceType: event.ServiceType,
		Amount:      event.Amount,
		RewardPoint: event.RewardPoint,
		CreatedAt:   event.CreatedAt.Unix(),
	}
	return proto.Marshal(e)
}
