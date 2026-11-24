package pipeline

// init registers the campaign buy pipeline.
func init() {
	Add(HasCreatives)
	Add(HasAuction)
	Add(ClearsMinBid)
}
