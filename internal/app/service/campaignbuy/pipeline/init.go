package pipeline

// init регистрирует пайплайн покупки кампании.
func init() {
	Add(HasCreatives)
	Add(HasAuction)
	Add(ClearsMinBid)
	Add(WithinSchedule)
	Add(HasBalance)
}
