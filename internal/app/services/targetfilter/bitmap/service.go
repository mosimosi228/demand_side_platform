package targetfilter

import "ad-network/demand/internal/domain"

// CampaignTargetFilter is the roaring bitmap implementation of domain.CampaignTargetFilter.
// Each format keeps the shared targets plus the targets that exist only for that format.
type CampaignTargetFilter struct {
	URL     *URLTargetIndex
	Video   *VideoTargetIndex
	Native  *NativeTargetIndex
	Display *DisplayTargetIndex
}

// Init fills URL, Video, Native and Display from the full campaign and target lists.
func (filter *CampaignTargetFilter) Init(campaigns []domain.CampaignBit, targets []domain.CampaignTarget) {
	filter.URL = newURLTargetIndex()
	filter.Video = newVideoTargetIndex()
	filter.Native = newNativeTargetIndex()
	filter.Display = newDisplayTargetIndex()

	formatOf := make(map[uint32]string, len(campaigns))
	for _, c := range campaigns {
		switch c.Format {
		case "url":
			filter.URL.shared.campaigns.Add(c.BitID)
		case "video":
			filter.Video.shared.campaigns.Add(c.BitID)
		case "native":
			filter.Native.shared.campaigns.Add(c.BitID)
		case "display":
			filter.Display.shared.campaigns.Add(c.BitID)
		default:
			continue
		}
		formatOf[c.BitID] = c.Format
	}

	for _, t := range targets {
		switch formatOf[t.BitID] {
		case "url":
			filter.URL.add(t)
		case "video":
			filter.Video.add(t)
		case "native":
			filter.Native.add(t)
		case "display":
			filter.Display.add(t)
		}
	}

	filter.URL.finish()
	filter.Video.finish()
	filter.Native.finish()
	filter.Display.finish()
}

// MatchURL returns campaign bits of the url index.
func (filter *CampaignTargetFilter) MatchURL(facts domain.URLBidRequestFacts) []uint32 {
	return filter.URL.Match(facts)
}

// MatchVideo returns campaign bits of the video index.
func (filter *CampaignTargetFilter) MatchVideo(facts domain.VideoBidRequestFacts) []uint32 {
	return filter.Video.Match(facts)
}

// MatchNative returns campaign bits of the native index.
func (filter *CampaignTargetFilter) MatchNative(facts domain.NativeBidRequestFacts) []uint32 {
	return filter.Native.Match(facts)
}

// MatchDisplay returns campaign bits of the display index.
func (filter *CampaignTargetFilter) MatchDisplay(facts domain.DisplayBidRequestFacts) []uint32 {
	return filter.Display.Match(facts)
}

var _ domain.CampaignTargetFilter = (*CampaignTargetFilter)(nil)
