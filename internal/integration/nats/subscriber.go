package nats

import (
	"context"
	"log"

	"github.com/nats-io/nats.go"
)

type MessageHandler func(ctx context.Context, key []byte, payload []byte) error

type Subscriber struct {
	conn *nats.Conn
}

func NewSubscriber(conn *nats.Conn) *Subscriber {
	return &Subscriber{conn: conn}
}

func (s *Subscriber) Subscribe(
	ctx context.Context,
	subject string,
	queue string,
	handler MessageHandler,
) error {
	sub, err := s.conn.QueueSubscribe(subject, queue, func(msg *nats.Msg) {
		if ctx.Err() != nil {
			return
		}
		key := []byte(msg.Header.Get("key"))
		if err := handler(ctx, key, msg.Data); err != nil {
			log.Printf("[NATS] handler error on %s: %v", subject, err)
		}
	})
	if err != nil {
		return err
	}

	go func() {
		<-ctx.Done()
		_ = sub.Drain()
	}()

	return nil
}
