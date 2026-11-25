package eventbus

import (
	"context"
	"sync"

	kitevent "github.com/mosimosi228/kit/eventbus"
)

// Mesh связывает несколько Memory как два DSP без NATS.
type Mesh struct {
	mu      sync.Mutex
	members []*Memory
}

// NewMesh собирает пустую сеть для тестов.
func NewMesh() *Mesh {
	return &Mesh{}
}

// Node добавляет процесс с уникальным именем.
func (m *Mesh) Node(name string) *Memory {
	n := &Memory{name: name, mesh: m, handlers: map[string]func(kitevent.Message){}}
	m.mu.Lock()
	m.members = append(m.members, n)
	m.mu.Unlock()
	return n
}

// Memory — шина одного тестового процесса. Publish доходит всем членам mesh, включая себя.
type Memory struct {
	name     string
	mesh     *Mesh
	mu       sync.Mutex
	handlers map[string]func(kitevent.Message)
}

func (m *Memory) Publish(ctx context.Context, msg kitevent.Message) error {
	_ = ctx
	if m == nil || m.mesh == nil {
		return nil
	}
	m.mesh.mu.Lock()
	peers := append([]*Memory(nil), m.mesh.members...)
	m.mesh.mu.Unlock()
	for _, peer := range peers {
		peer.dispatch(msg)
	}
	return nil
}

func (m *Memory) RegisterHandler(entity string, fn func(kitevent.Message)) {
	if m == nil || entity == "" || fn == nil {
		return
	}
	m.mu.Lock()
	m.handlers[entity] = fn
	m.mu.Unlock()
}

func (m *Memory) Close() error { return nil }

func (m *Memory) dispatch(msg kitevent.Message) {
	m.mu.Lock()
	fn := m.handlers[msg.Entity]
	m.mu.Unlock()
	if fn != nil {
		fn(msg)
	}
}
