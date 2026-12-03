package display

// init регистрирует display-пайплайн.
func init() {
	Add(CheckAuctionCategories)
	Add(CheckSource)
	Add(FilterRequestTargets)
	Add(Whitelist)
	Add(Blacklist)
	Add(FilterCampaigns)
	Add(CheckWSeat)
	Add(CheckBSeat)
	Add(CheckHours)
	Add(FilterCreatives)
	Add(FilterCPM)
	Add(Draw)
	Add(BuildBid)
}
