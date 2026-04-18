package nats

import (
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func NewConnection(url string) (*nats.Conn, error) {
	opts := []nats.Option{
		nats.Name("user-order-history"),
		nats.ReconnectWait(2 * time.Second),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("[NATS] disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("[NATS] reconnected to %s", nc.ConnectedUrl())
		}),
	}
	return nats.Connect(url, opts...)
}
