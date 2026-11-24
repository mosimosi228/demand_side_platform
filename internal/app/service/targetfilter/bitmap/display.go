package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// DisplayTargetIndex — набор битмапов таргетов display-кампаний.
// Тип баннера, MIME и размер читаются из креатива, поэтому это не биты кампании.
type DisplayTargetIndex struct {
	shared sharedTargetBitmaps
}

func newDisplayTargetIndex() *DisplayTargetIndex {
	return &DisplayTargetIndex{shared: newSharedTargetBitmaps()}
}

// Match возвращает биты display-кампаний, прошедшие общие таргеты.
func (ix *DisplayTargetIndex) Match(r domain.DisplayBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(ix.shared.bitmaps(r.BidRequestFacts)...).ToArray()
}

func (ix *DisplayTargetIndex) add(t domain.CampaignTarget) {
	ix.shared.add(t)
}

func (ix *DisplayTargetIndex) finish() {
	ix.shared.finish()
}
