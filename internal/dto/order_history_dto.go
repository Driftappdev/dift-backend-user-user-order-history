package dto

import (
	"time"

	"dift_userinfo_go/user-order-history/internal/model"
	pb "dift_userinfo_go/user-order-history/proto/pb/order_history"

	"google.golang.org/protobuf/proto"
)

func OrderFromPayload(payload []byte) (model.OrderHistory, error) {
	var e pb.OrderEvent
	if err := proto.Unmarshal(payload, &e); err != nil {
		return model.OrderHistory{}, err
	}

	return model.OrderHistory{
		OrderID:     e.OrderId,
		UserID:      e.UserId,
		ServiceType: e.ServiceType,
		ServiceName: e.ServiceName,
		Amount:      e.Amount,
		Currency:    e.Currency,
		Status:      e.Status,
		Description: e.Description,
		CreatedAt:   time.Unix(e.CreatedAt, 0),
		UpdatedAt:   time.Unix(e.UpdatedAt, 0),
	}, nil
}
