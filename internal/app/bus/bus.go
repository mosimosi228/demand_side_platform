package bus

import (
	"context"
	"errors"
	"fmt"

	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

var local *eventbuslocal.Bus

// Set сохраняет шину процесса.
func Set(b *eventbuslocal.Bus) {
	local = b
}

// Fanout отдаёт локальным подписчикам. Без шины — no-op.
func Fanout(msg eventbus.Message) {
	if local == nil {
		return
	}
	local.Fanout(msg)
}

// Submit выполняет запись и ждёт строку.
func Submit(ctx context.Context, msg eventbus.Message) (any, error) {
	if local == nil {
		return nil, errors.New("bus: not open")
	}
	return local.Submit(ctx, msg)
}

// Ack проверяет, что обработчик удаления завершился.
func Ack(res any, entity string) error {
	if ok, _ := res.(bool); !ok {
		return fmt.Errorf("%s: empty result", entity)
	}
	return nil
}
