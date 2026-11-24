package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// VideoTargetIndex — битмап таргетов видео-кампаний.
// Placement, Linear, Start delay, Pod и Skip — поля креатива, не таргеты кампании.
type VideoTargetIndex struct {
	shared sharedTargetBitmaps
}

func newVideoTargetIndex() *VideoTargetIndex {
	return &VideoTargetIndex{shared: newSharedTargetBitmaps()}
}

// Match возвращает биты видео-кампаний, которые прошли общие таргеты.
func (ix *VideoTargetIndex) Match(r domain.VideoBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}

	return roaring.FastAnd(ix.shared.bitmaps(r.BidRequestFacts)...).ToArray()
}

func (ix *VideoTargetIndex) add(t domain.CampaignTarget) {
	ix.shared.add(t)
}

func (ix *VideoTargetIndex) finish() {
	ix.shared.finish()
}
