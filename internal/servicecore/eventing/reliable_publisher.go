package eventing

import (
	"context"
	"fmt"
	"time"

	eventpublisher "dift_userinfo_go/user-order-history/internal/interface/event_publisher"
	"dift_userinfo_go/user-order-history/internal/servicecore/queue"
)

type ReliablePublisher struct {
	raw    eventpublisher.Publisher
	outbox *queue.Outbox
}

func NewReliablePublisher(raw eventpublisher.Publisher) (*ReliablePublisher, error) {
	outbox, err := queue.NewOutbox(queue.OutboxConfig{
		Relay: func(ctx context.Context, batch []*queue.Message) error {
			for _, msg := range batch {
				key := []byte(msg.Metadata["event_key"])
				if err := raw.Publish(ctx, msg.Topic, key, msg.Body); err != nil {
					return err
				}
			}
			return nil
		},
		Log:                 newQueueLogger("user-order-history.publisher"),
		ReloadPending:       false,
		WorkerCount:         2,
		MaxBatchSize:        32,
		BatchLingerDuration: 10 * time.Millisecond,
		MaxRelayAttempts:    5,
	})
	if err != nil {
		return nil, err
	}
	return &ReliablePublisher{raw: raw, outbox: outbox}, nil
}

func (p *ReliablePublisher) Publish(ctx context.Context, subject string, key []byte, payload []byte) error {
	return p.outbox.Enqueue(ctx, &queue.Message{
		ID:        fmt.Sprintf("%d-%s-%s", time.Now().UnixNano(), subject, string(key)),
		SenderID:  "user-order-history",
		Topic:     subject,
		Priority:  queue.PriorityHigh,
		Body:      append([]byte(nil), payload...),
		Timestamp: time.Now().UTC(),
		Metadata: map[string]string{
			"event_key": string(key),
		},
	})
}

func (p *ReliablePublisher) Close() error {
	if p.outbox != nil {
		return p.outbox.Close()
	}
	return nil
}
