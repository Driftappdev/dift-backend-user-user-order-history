package nats

import (
	"context"
	"errors"

	eventpublisher "dift_userinfo_go/user-order-history/internal/interface/event_publisher"
	"github.com/nats-io/nats.go"
)

type Producer struct {
	conn *nats.Conn
}

var _ eventpublisher.Publisher = (*Producer)(nil)

func NewProducer(conn *nats.Conn) *Producer {
	return &Producer{conn: conn}
}

func (p *Producer) Publish(
	ctx context.Context,
	subject string,
	key []byte,
	payload []byte,
) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if p.conn == nil || p.conn.IsClosed() {
		return errors.New("nats connection is closed")
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    payload,
		Header:  nats.Header{},
	}
	if len(key) > 0 {
		msg.Header.Set("key", string(key))
	}

	if err := p.conn.PublishMsg(msg); err != nil {
		return err
	}

	return p.conn.Flush()
}
