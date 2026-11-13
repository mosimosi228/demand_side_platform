package cache

import (
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/cache"
	"log/slog"
	"sync"
)

const (
	defaultCapacity = 1_000
	listCapacity    = 500
	sessionCapacity = 5_000
)

// Page holds one cached page of rows and the total count.
type Page[T any] struct {
	Rows  []T
	Total int64
}

var (
	once sync.Once
)

// Init initializes all in-memory LRU caches once.
func Init() {
	once.Do(func() {
		*cache.LRUCache[uuid.UUID, *mapping.Project]
		slog.Info("cache initialized")
	})
}
