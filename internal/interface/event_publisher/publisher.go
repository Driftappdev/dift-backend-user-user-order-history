package event_publisher

import "context"

type Publisher interface {
	Publish(ctx context.Context, subject string, key []byte, payload []byte) error
}
