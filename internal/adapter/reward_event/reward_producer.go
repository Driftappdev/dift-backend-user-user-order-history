package redpanda

import (
	"context"

	"dift_userinfo_go/user-order-history/internal/dto"
	eventpublisher "dift_userinfo_go/user-order-history/internal/interface/event_publisher"
	"dift_userinfo_go/user-order-history/internal/model"

	infra "dift_userinfo_go/user-order-history/internal/interface/redpanda"
)

type RewardProducer struct {
	producer eventpublisher.Publisher
	subject  string
}

var _ infra.RewardProducerPort = (*RewardProducer)(nil)

func NewRewardProducer(
	producer eventpublisher.Publisher,
	subject string,
) infra.RewardProducerPort {
	return &RewardProducer{
		producer: producer,
		subject:  subject,
	}
}

func (p *RewardProducer) SendReward(
	ctx context.Context,
	event model.RewardEvent,
) error {
	payload, err := dto.RewardToPayload(event)
	if err != nil {
		return err
	}

	return p.producer.Publish(
		ctx, p.subject, []byte(event.UserID), payload)
}

func (p *RewardProducer) Close() error {
	return nil
}
