package eventbus

import (
	"context"

	kitevent "github.com/mosimosi228/kit/eventbus"
)

// Bus — JetStream или заглушка. Пустой url даёт Nop: Publish ничего не делает.
type Bus interface {
	Publish(ctx context.Context, msg kitevent.Message) error
	RegisterHandler(entity string, fn func(kitevent.Message))
	Close() error
}

type nop struct{}

// Nop — один процесс без NATS.
func Nop() Bus { return nop{} }

func (nop) Publish(context.Context, kitevent.Message) error { return nil }

func (nop) RegisterHandler(string, func(kitevent.Message)) {}

func (nop) Close() error { return nil }
