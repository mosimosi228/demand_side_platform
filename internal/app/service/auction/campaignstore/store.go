package campaignstore

import (
	"sync"

	"ad-network/demand/internal/domain"
)

var (
	mu      sync.RWMutex
	current = map[uint32]domain.Campaign{}
)

// Replace swaps the whole in-memory campaign store indexed by bit_id.
func Replace(next map[uint32]domain.Campaign) {
	if next == nil {
		next = map[uint32]domain.Campaign{}
	}
	mu.Lock()
	current = next
	mu.Unlock()
}

// Set stores one campaign DTO by bit_id without dropping the rest.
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

// Get returns the campaign DTO stored for bitID.
func Get(bitID uint32) (domain.Campaign, bool) {
	mu.RLock()
	row, ok := current[bitID]
	mu.RUnlock()
	return row, ok
}
