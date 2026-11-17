package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// DisplayTargetIndex is the target bitmap set of display campaigns.
type DisplayTargetIndex struct {
	shared     sharedTargetBitmaps
	bannerSize *dimensionBitmaps
	btype      *dimensionBitmaps
	api        *dimensionBitmaps
	mimes      *dimensionBitmaps
	expDir     *dimensionBitmaps
	vcm        *dimensionBitmaps
}

func newDisplayTargetIndex() *DisplayTargetIndex {
	return &DisplayTargetIndex{
		shared:     newSharedTargetBitmaps(),
		bannerSize: newDimensionBitmaps(),
		btype:      newDimensionBitmaps(),
		api:        newDimensionBitmaps(),
		mimes:      newDimensionBitmaps(),
		expDir:     newDimensionBitmaps(),
		vcm:        newDimensionBitmaps(),
	}
}

// Match returns display campaign bits that pass shared targets and display targets.
func (ix *DisplayTargetIndex) Match(r domain.DisplayBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(append(ix.shared.bitmaps(r.BidRequestFacts),
		ix.bannerSize.getID(r.BannerSize),
		ix.btype.getID(r.BType),
		ix.api.getID(r.API),
		ix.mimes.getID(r.Mimes),
		ix.expDir.getID(r.ExpDir),
		ix.vcm.getBool(r.VCM),
	)...).ToArray()
}

func (ix *DisplayTargetIndex) add(t domain.CampaignTarget) {
	if ix.shared.add(t) {
		return
	}
	var d *dimensionBitmaps
	switch t.Dimension {
	case "banner_size":
		d = ix.bannerSize
	case "btype":
		d = ix.btype
	case "api":
		d = ix.api
	case "mimes":
		d = ix.mimes
	case "expdir":
		d = ix.expDir
	case "vcm":
		d = ix.vcm
	default:
		return
	}
	d.add(t.TargetFlag, t.IsExclude, t.BitID)
}

func (ix *DisplayTargetIndex) finish() {
	ix.shared.finish()
	ix.bannerSize.finish(ix.shared.campaigns)
	ix.btype.finish(ix.shared.campaigns)
	ix.api.finish(ix.shared.campaigns)
	ix.mimes.finish(ix.shared.campaigns)
	ix.expDir.finish(ix.shared.campaigns)
	ix.vcm.finish(ix.shared.campaigns)
}
