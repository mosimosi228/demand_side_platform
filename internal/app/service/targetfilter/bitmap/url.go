package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// URLTargetIndex is the target bitmap set of url campaigns.
type URLTargetIndex struct {
	shared sharedTargetBitmaps
}

func newURLTargetIndex() *URLTargetIndex {
	return &URLTargetIndex{shared: newSharedTargetBitmaps()}
}

// Match returns url campaign bits that pass every url target. The slice is sorted.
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
