package stat

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	kitevent "github.com/mosimosi228/kit/eventbus"
)

func idString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return ""
	}
}

// Ingest достаёт снимок и кладёт событие в буфер. Нет снимка или тест аукциона — ничего.
func Ingest(ctx context.Context, look *Lookup, buf Buffer, kind Kind, bidID string) {
	if trace.From(ctx) != nil {
		return
	}
	if look == nil || buf == nil || bidID == "" {
		return
	}
	snap, ok := look.Get(bidID)
	if !ok {
		return
	}
	buf.Add(Build(snap, kind))
}

// Emit шлёт локальный Fanout entity=stat. В NATS каталога это не входит.
func Emit(kind Kind, bidID string) {
	bus.Fanout(kitevent.Message{
		Entity:   domain.EntityStat,
		EntityID: bidID,
		Meta:     map[string]any{"event": string(kind)},
	})
}

// Handler — подписчик локального Fanout.
func Handler(look *Lookup, buf Buffer) func(kitevent.Message) {
	return func(msg kitevent.Message) {
		kind, _ := msg.Meta["event"].(string)
		Ingest(context.Background(), look, buf, Kind(kind), idString(msg.EntityID))
	}
}
