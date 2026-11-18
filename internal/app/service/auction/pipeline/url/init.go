package url

// init registers the url pipeline.
func init() {
	Add(CheckAuctionCategories)
	Add(CheckSource)
	Add(FilterRequestTargets)
	Add(Whitelist)
	Add(Blacklist)
}
