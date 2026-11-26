package stat

import "github.com/google/uuid"

// Allow сужает id кампаний. Запрошенные, которых нет в списке, отбрасываются; все чужие — пусто.
func Allow(seeAll bool, requested []uuid.UUID, visible []uuid.UUID) []uuid.UUID {
	_ = seeAll
	if len(requested) == 0 {
		out := make([]uuid.UUID, 0, len(visible))
		for _, id := range visible {
			if id != uuid.Nil {
				out = append(out, id)
			}
		}
		return out
	}
	ok := make(map[uuid.UUID]struct{}, len(visible))
	for _, id := range visible {
		if id != uuid.Nil {
			ok[id] = struct{}{}
		}
	}
	out := make([]uuid.UUID, 0, len(requested))
	seen := make(map[uuid.UUID]struct{}, len(requested))
	for _, id := range requested {
		if id == uuid.Nil {
			continue
		}
		if _, vis := ok[id]; !vis {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// NopReader — нет ClickHouse.
type NopReader struct{}

// Aggregate всегда пустой список, не nil.
func (NopReader) Aggregate(Query, []uuid.UUID) []Row {
	return []Row{}
}
