package stat

import "sync"

type memBuffer struct {
	mu    sync.Mutex
	sink  Sink
	max   int
	items []Event
}

// NewBuffer копит до max строк и отдаёт sink батчем. max <= 0 даёт 1000.
func NewBuffer(sink Sink, batch, max int) Buffer {
	if max <= 0 {
		max = 1000
	}
	if batch > 0 && max < batch {
		max = batch
	}
	return &memBuffer{sink: sink, max: max}
}

// Add кладёт событие. Буфер полный — дроп.
func (b *memBuffer) Add(e Event) {
	if b == nil || b.sink == nil {
		return
	}
	b.mu.Lock()
	if len(b.items) >= b.max {
		b.mu.Unlock()
		return
	}
	b.items = append(b.items, e)
	b.mu.Unlock()
}

// Flush отдаёт накопленное sink и очищает буфер.
func (b *memBuffer) Flush() {
	if b == nil || b.sink == nil {
		return
	}
	b.mu.Lock()
	batch := b.items
	b.items = nil
	b.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	b.sink.Insert(batch)
}
