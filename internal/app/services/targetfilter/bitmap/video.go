package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// VideoTargetIndex is the target bitmap set of video campaigns.
type VideoTargetIndex struct {
	shared         sharedTargetBitmaps
	placement      *dimensionBitmaps
	linearity      *dimensionBitmaps
	startDelay     *dimensionBitmaps
	playbackMethod *dimensionBitmaps
	protocols      *dimensionBitmaps
	api            *dimensionBitmaps
	mimes          *dimensionBitmaps
	podSeq         *dimensionBitmaps
	skippable      *dimensionBitmaps
	rewarded       *dimensionBitmaps
}

func newVideoTargetIndex() *VideoTargetIndex {
	return &VideoTargetIndex{
		shared:         newSharedTargetBitmaps(),
		placement:      newDimensionBitmaps(),
		linearity:      newDimensionBitmaps(),
		startDelay:     newDimensionBitmaps(),
		playbackMethod: newDimensionBitmaps(),
		protocols:      newDimensionBitmaps(),
		api:            newDimensionBitmaps(),
		mimes:          newDimensionBitmaps(),
		podSeq:         newDimensionBitmaps(),
		skippable:      newDimensionBitmaps(),
		rewarded:       newDimensionBitmaps(),
	}
}

// Match returns video campaign bits that pass shared targets and video targets.
func (ix *VideoTargetIndex) Match(r domain.VideoBidRequestFacts) []uint32 {
	if ix == nil {
		return nil
	}
	return roaring.FastAnd(append(ix.shared.bitmaps(r.BidRequestFacts),
		ix.placement.getID(r.Placement),
		ix.linearity.getID(r.Linearity),
		ix.startDelay.getID(r.StartDelay),
		ix.playbackMethod.getID(r.PlaybackMethod),
		ix.protocols.getID(r.Protocols),
		ix.api.getID(r.API),
		ix.mimes.getID(r.Mimes),
		ix.podSeq.getID(r.PodSeq),
		ix.skippable.getBool(r.Skippable),
		ix.rewarded.getBool(r.Rewarded),
	)...).ToArray()
}

func (ix *VideoTargetIndex) add(t domain.CampaignTarget) {
	if ix.shared.add(t) {
		return
	}
	var d *dimensionBitmaps
	switch t.Dimension {
	case "placement":
		d = ix.placement
	case "linearity":
		d = ix.linearity
	case "startdelay":
		d = ix.startDelay
	case "playbackmethod":
		d = ix.playbackMethod
	case "protocols":
		d = ix.protocols
	case "api":
		d = ix.api
	case "mimes":
		d = ix.mimes
	case "podseq":
		d = ix.podSeq
	case "skippable":
		d = ix.skippable
	case "rewarded":
		d = ix.rewarded
	default:
		return
	}
	d.add(t.TargetFlag, t.IsExclude, t.BitID)
}

func (ix *VideoTargetIndex) finish() {
	ix.shared.finish()
	ix.placement.finish(ix.shared.campaigns)
	ix.linearity.finish(ix.shared.campaigns)
	ix.startDelay.finish(ix.shared.campaigns)
	ix.playbackMethod.finish(ix.shared.campaigns)
	ix.protocols.finish(ix.shared.campaigns)
	ix.api.finish(ix.shared.campaigns)
	ix.mimes.finish(ix.shared.campaigns)
	ix.podSeq.finish(ix.shared.campaigns)
	ix.skippable.finish(ix.shared.campaigns)
	ix.rewarded.finish(ix.shared.campaigns)
}
