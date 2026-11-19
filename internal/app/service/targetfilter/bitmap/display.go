package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// DisplayTargetIndex is the target bitmap set of display campaigns.
// Banner type, MIME and size are read from the creative, so they are not campaign bits.
type DisplayTargetIndex struct {
	shared sharedTargetBitmaps
}

func newDisplayTargetIndex() *DisplayTargetIndex {
	return &DisplayTargetIndex{shared: newSharedTargetBitmaps()}
}

// Match returns display campaign bits that pass shared targets.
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
