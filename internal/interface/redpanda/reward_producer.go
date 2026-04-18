package reward

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/model"
)

// ==============================
// Infra abstraction
// ==============================

// Producer เป็น abstraction ของ infra (Kafka / Redpanda / อื่น ๆ)
type Producer interface {
	Send(
		ctx context.Context,
		topic string,
		key []byte,
		value []byte,
	) error
	Close() error
}

// ==============================
// Business port
// ==============================

// RewardProducerPort เป็น port สำหรับส่ง Reward event
type RewardProducerPort interface {
	SendReward(
		ctx context.Context,
		event model.RewardEvent,
	) error
	Close() error
}
