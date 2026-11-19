package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// NativeTargetIndex is the target bitmap set of native campaigns.
// Assets, image aspect and native version are read from the creative.
// Context subtype is not a target.
type NativeTargetIndex struct {
	shared        sharedTargetBitmaps
	context       *dimensionBitmaps
	placementType *dimensionBitmaps
}

func newNativeTargetIndex() *NativeTargetIndex {
	return &NativeTargetIndex{
		shared:        newSharedTargetBitmaps(),
		context:       newDimensionBitmaps(),
		placementType: newDimensionBitmaps(),
	}
}

// Match returns native campaign bits that pass shared targets, context and placement type.
func (ix *NativeTargetIndex) Match(r domain.NativeBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(append(ix.shared.bitmaps(r.BidRequestFacts),
		ix.context.getID(r.Context),
		ix.placementType.getID(r.PlacementType),
	)...).ToArray()
}

func (ix *NativeTargetIndex) add(t domain.CampaignTarget) {
	if ix.shared.add(t) {
		return
	}
	var d *dimensionBitmaps
	switch t.Dimension {
	case "context":
		d = ix.context
	case "plcmttype":
		d = ix.placementType
	default:
		return
	}
	d.add(t.TargetFlag, t.IsExclude, t.BitID)
}

func (ix *NativeTargetIndex) finish() {
	ix.shared.finish()
	ix.context.finish(ix.shared.campaigns)
	ix.placementType.finish(ix.shared.campaigns)
}
