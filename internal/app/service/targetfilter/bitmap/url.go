package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// URLTargetIndex — набор битмапов таргетов url-кампаний.
type URLTargetIndex struct {
	shared sharedTargetBitmaps
}

func newURLTargetIndex() *URLTargetIndex {
	return &URLTargetIndex{shared: newSharedTargetBitmaps()}
}

// Match возвращает биты url-кампаний, прошедшие каждый url-таргет. Срез отсортирован.
func (ix *URLTargetIndex) Match(r domain.URLBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(ix.shared.bitmaps(r.BidRequestFacts)...).ToArray()
}

func (ix *URLTargetIndex) add(t domain.CampaignTarget) {
	ix.shared.add(t)
}

func (ix *URLTargetIndex) finish() {
	ix.shared.finish()
}
