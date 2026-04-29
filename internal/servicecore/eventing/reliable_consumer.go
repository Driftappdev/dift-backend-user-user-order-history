package eventing

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"

	"dift_userinfo_go/user-order-history/internal/servicecore/queue"
)

type ReliableSubscriber struct {
	inbox *queue.Inbox
	dlq   *queue.DLQ
}

func NewReliableSubscriber() (*ReliableSubscriber, error) {
	inbox := queue.NewInbox(queue.InboxConfig{
		DedupeEnabled:      true,
		DefaultMaxAttempts: 3,
		Log:                newQueueLogger("user-order-history.consumer"),
	})
	dlq, err := queue.NewDLQ(queue.DLQConfig{
		Storage:         queue.NewInMemoryDLQStorage(),
		Log:             newQueueLogger("user-order-history.consumer.dlq"),
		DefaultTTL:      24 * time.Hour,
		PoisonThreshold: 3,
		ReplayInbox:     inbox,
	})
	if err != nil {
		return nil, err
	}
	return &ReliableSubscriber{inbox: inbox, dlq: dlq}, nil
}

func (s *ReliableSubscriber) Wrap(ctx context.Context, subject string, handler func(context.Context, []byte, []byte) error) func(context.Context, []byte, []byte) error {
	return func(callCtx context.Context, key []byte, payload []byte) error {
		msg := &queue.Message{
			ID:          buildMessageID(subject, key, payload),
			SenderID:    "nats",
			Topic:       subject,
			Priority:    queue.PriorityHigh,
			Body:        append([]byte(nil), payload...),
			MaxAttempts: 3,
			Timestamp:   time.Now().UTC(),
			Metadata: map[string]string{
				"event_key": string(key),
			},
		}
		if err := s.inbox.Submit(msg); err != nil {
			return err
		}
		queued, err := s.inbox.Consume(callCtx)
		if err != nil {
			return err
		}
		queued.Attempts++
		err = handler(callCtx, []byte(queued.Metadata["event_key"]), queued.Body)
		if err != nil && queued.Attempts >= queued.MaxAttempts {
			_ = s.dlq.Send(ctx, queued, err)
			return nil
		}
		return err
	}
}

func buildMessageID(subject string, key, payload []byte) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(subject))
	_, _ = h.Write(key)
	_, _ = h.Write(payload)
	return fmt.Sprintf("%x", h.Sum64())
}
