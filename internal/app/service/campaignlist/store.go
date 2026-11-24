package campaignlist

import (
	"sync"

	"ad-network/demand/internal/domain"
)

type campaignLists struct {
	white map[domain.ListType][]string
	black map[domain.ListType][]string
}

var (
	mu      sync.RWMutex
	current = map[uint32]campaignLists{}
)

// Replace подменяет весь набор списков в памяти.
func Replace(next map[uint32]campaignLists) {
	if next == nil {
		next = map[uint32]campaignLists{}
	}

	mu.Lock()
	current = next
	mu.Unlock()
}

// Set кладёт списки одной кампании и сохраняет остальной набор в памяти.
func Set(bitID uint32, white, black map[domain.ListType][]string) {
	mu.Lock()
	next := make(map[uint32]campaignLists, len(current)+1)

	for id, lists := range current {
		next[id] = lists
	}

	next[bitID] = campaignLists{white: white, black: black}
	current = next
	mu.Unlock()
}

func listsOf(bitID uint32) (campaignLists, bool) {
	mu.RLock()
	row, ok := current[bitID]
	mu.RUnlock()

	return row, ok
}
