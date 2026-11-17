package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// NativeTargetIndex is the target bitmap set of native campaigns.
type NativeTargetIndex struct {
	shared         sharedTargetBitmaps
	context        *dimensionBitmaps
	contextSubtype *dimensionBitmaps
	placementType  *dimensionBitmaps
	version        *dimensionBitmaps
	asset          *dimensionBitmaps
	imageAspect    *dimensionBitmaps
}

func newNativeTargetIndex() *NativeTargetIndex {
	return &NativeTargetIndex{
		shared:         newSharedTargetBitmaps(),
		context:        newDimensionBitmaps(),
		contextSubtype: newDimensionBitmaps(),
		placementType:  newDimensionBitmaps(),
		version:        newDimensionBitmaps(),
		asset:          newDimensionBitmaps(),
		imageAspect:    newDimensionBitmaps(),
	}
}

// Match returns native campaign bits that pass shared targets and native targets.
func (ix *NativeTargetIndex) Match(r domain.NativeBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(append(ix.shared.bitmaps(r.BidRequestFacts),
		ix.context.getID(r.Context),
		ix.contextSubtype.getID(r.ContextSubtype),
		ix.placementType.getID(r.PlacementType),
		ix.version.getID(r.Version),
		ix.asset.getID(r.Asset),
		ix.imageAspect.getID(r.ImageAspect),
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
	case "contextsubtype":
		d = ix.contextSubtype
	case "plcmttype":
		d = ix.placementType
	case "ver":
		d = ix.version
	case "asset":
		d = ix.asset
	case "image_aspect":
		d = ix.imageAspect
	default:
		return
	}
	d.add(t.TargetFlag, t.IsExclude, t.BitID)
}

func (ix *NativeTargetIndex) finish() {
	ix.shared.finish()
	ix.context.finish(ix.shared.campaigns)
	ix.contextSubtype.finish(ix.shared.campaigns)
	ix.placementType.finish(ix.shared.campaigns)
	ix.version.finish(ix.shared.campaigns)
	ix.asset.finish(ix.shared.campaigns)
	ix.imageAspect.finish(ix.shared.campaigns)
}
