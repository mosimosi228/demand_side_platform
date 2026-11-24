package campaignstore

import (
	"sync"

	"ad-network/demand/internal/domain"
)

var (
	mu      sync.RWMutex
	current = map[uint32]domain.Campaign{}
)

// Replace подменяет всё хранилище кампаний в памяти, индексированное по bit_id.
func Replace(next map[uint32]domain.Campaign) {
	if next == nil {
		next = map[uint32]domain.Campaign{}
	}
	mu.Lock()
	current = next
	mu.Unlock()
}

// Set кладёт одно DTO кампании по bit_id, не сбрасывая остальные.
func Set(campaign domain.Campaign) {
	mu.Lock()
	next := make(map[uint32]domain.Campaign, len(current)+1)
	for id, row := range current {
		next[id] = row
	}
	next[campaign.BitID] = campaign
	current = next
	mu.Unlock()
}

// Get возвращает DTO кампании, сохранённый для bitID.
func Get(bitID uint32) (domain.Campaign, bool) {
	mu.RLock()
	row, ok := current[bitID]
	mu.RUnlock()
	return row, ok
}
