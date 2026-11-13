package bus

import (
	"context"
	"errors"
	"fmt"

	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

var local *eventbuslocal.Bus

// Set stores the process bus.
func Set(b *eventbuslocal.Bus) {
	local = b
}

// Submit runs a write and waits for the row.
func Submit(ctx context.Context, msg eventbus.Message) (any, error) {
	if local == nil {
		return nil, errors.New("bus: not open")
	}
	return local.Submit(ctx, msg)
}

// Ack checks that a delete handler finished.
func Ack(res any, entity string) error {
	if ok, _ := res.(bool); !ok {
		return fmt.Errorf("%s: empty result", entity)
	}
	return nil
}
