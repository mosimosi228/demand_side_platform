package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	kitevent "github.com/mosimosi228/kit/eventbus"
	"github.com/nats-io/nats.go"
)

const (
	streamName     = "EVENTBUS"
	subject        = "eventbus.>"
	streamMaxAge   = 7 * 24 * time.Hour
	fetchTimeout   = 3 * time.Second
	reconnectWait  = 2 * time.Second
	ackWait        = 30 * time.Second
	maxDeliver     = 5
	fetchBatch     = 100
	consumerPrefix = "eventbus-worker-"
)

// Options задаёт JetStream. URL и Name обязательны.
type Options struct {
	URL         string
	Name        string
	OnReconnect func()
}

type natsBus struct {
	conn     *nats.Conn
	js       nats.JetStreamContext
	sub      *nats.Subscription
	mu       sync.RWMutex
	handlers map[string]func(kitevent.Message)
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

// Open подключается к NATS, создаёт stream и durable consumer eventbus-worker-{name}.
// Общее имя consumer на двух процессах — JetStream отдаёт сообщение одному: второй LRU не сбросится.
func Open(opt Options) (Bus, error) {
	if strings.TrimSpace(opt.URL) == "" {
		return nil, fmt.Errorf("eventbus: url is required")
	}
	name := strings.TrimSpace(opt.Name)
	if name == "" {
		return nil, fmt.Errorf("eventbus: name is required")
	}
	consumer := consumerPrefix + name

	nc, err := nats.Connect(opt.URL,
		nats.Name(name),
		nats.ReconnectWait(reconnectWait),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			slog.Warn("nats disconnected", slog.Any("err", err))
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			slog.Info("nats reconnected")
			if opt.OnReconnect == nil {
				return
			}
			go opt.OnReconnect()
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("eventbus: connect: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		_ = nc.Drain()
		return nil, fmt.Errorf("eventbus: jetstream: %w", err)
	}

	if _, err := js.StreamInfo(streamName); err != nil {
		if err != nats.ErrStreamNotFound {
			_ = nc.Drain()
			return nil, fmt.Errorf("eventbus: stream info: %w", err)
		}
		if _, err := js.AddStream(&nats.StreamConfig{
			Name:      streamName,
			Subjects:  []string{subject},
			Retention: nats.LimitsPolicy,
			MaxAge:    streamMaxAge,
			Storage:   nats.FileStorage,
			Replicas:  1,
		}); err != nil {
			_ = nc.Drain()
			return nil, fmt.Errorf("eventbus: add stream: %w", err)
		}
		slog.Info("nats stream created", slog.String("name", streamName))
	}

	runCtx, cancel := context.WithCancel(context.Background())
	b := &natsBus{
		conn:     nc,
		js:       js,
		handlers: map[string]func(kitevent.Message){},
		ctx:      runCtx,
		cancel:   cancel,
	}

	sub, err := js.PullSubscribe(subject, consumer,
		nats.BindStream(streamName),
		nats.AckWait(ackWait),
		nats.MaxDeliver(maxDeliver),
		nats.DeliverNew(),
	)
	if err != nil {
		cancel()
		_ = nc.Drain()
		return nil, fmt.Errorf("eventbus: subscribe: %w", err)
	}
	b.sub = sub
	b.wg.Add(1)
	go b.worker()

	slog.Info("nats eventbus ready", slog.String("consumer", consumer), slog.String("stream", streamName))
	return b, nil
}

func (b *natsBus) worker() {
	defer b.wg.Done()
	for {
		select {
		case <-b.ctx.Done():
			return
		default:
			ctx, cancel := context.WithTimeout(b.ctx, fetchTimeout)
			msgs, err := b.sub.Fetch(fetchBatch, nats.Context(ctx))
			cancel()
			if err != nil {
				if err != nats.ErrTimeout && err != context.Canceled && err.Error() != "context deadline exceeded" {
					slog.Error("eventbus fetch failed", slog.Any("err", err))
				}
				continue
			}
			for _, msg := range msgs {
				go b.process(msg)
			}
		}
	}
}

func (b *natsBus) process(m *nats.Msg) {
	var payload kitevent.Message
	if err := json.Unmarshal(m.Data, &payload); err != nil {
		slog.Warn("eventbus invalid payload", slog.Any("err", err))
		_ = m.Nak()
		return
	}
	if err := b.dispatch(payload); err != nil {
		_ = m.Nak()
		return
	}
	_ = m.Ack()
}

func (b *natsBus) dispatch(payload kitevent.Message) (err error) {
	b.mu.RLock()
	handler, ok := b.handlers[payload.Entity]
	b.mu.RUnlock()
	if !ok {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			slog.Error("eventbus handler panic", slog.Any("recover", r), slog.String("entity", payload.Entity))
			err = fmt.Errorf("handler panic: %v", r)
		}
	}()
	handler(payload)
	return nil
}

// Publish только в JetStream. Локальный Fanout уже прошёл. Свой durable пропустит meta.from.
func (b *natsBus) Publish(ctx context.Context, msg kitevent.Message) error {
	_ = ctx
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("eventbus: marshal: %w", err)
	}
	subj := "eventbus." + msg.Entity
	if _, err := b.js.Publish(subj, data); err != nil {
		return fmt.Errorf("eventbus: publish: %w", err)
	}
	return nil
}

func (b *natsBus) RegisterHandler(entity string, fn func(kitevent.Message)) {
	if b == nil || entity == "" || fn == nil {
		return
	}
	b.mu.Lock()
	b.handlers[entity] = fn
	b.mu.Unlock()
}

func (b *natsBus) Close() error {
	if b == nil {
		return nil
	}
	b.cancel()
	b.wg.Wait()
	if b.sub != nil {
		_ = b.sub.Unsubscribe()
	}
	if b.conn != nil {
		_ = b.conn.Drain()
	}
	slog.Info("nats eventbus closed")
	return nil
}
