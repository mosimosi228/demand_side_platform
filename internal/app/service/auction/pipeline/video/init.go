package video

// init registers the video pipeline.
func init() {
	Add(CheckAuctionCategories)
	Add(CheckSource)
	Add(FilterRequestTargets)
	Add(Whitelist)
	Add(Blacklist)
	Add(FilterCampaigns)
	Add(FilterCreatives)
	Add(FilterCPM)
	Add(Draw)
	Add(BuildBid)
}
