package request

// GetStats — фильтр GET /stats. group_by — срез; остальные поля — WHERE, через запятую.
type GetStats struct {
	From          string `query:"from" validate:"omitempty"`
	To            string `query:"to" validate:"omitempty"`
	GroupBy       string `query:"group_by" validate:"omitempty,max=32"`
	Clock         string `query:"clock" validate:"omitempty,oneof=owner viewer"`
	CampaignID    string `query:"campaign_id" validate:"omitempty,max=4096"`
	CreativeID    string `query:"creative_id" validate:"omitempty,max=4096"`
	AuctionID     string `query:"auction_id" validate:"omitempty,max=4096"`
	SourceID      string `query:"source_id" validate:"omitempty,max=4096"`
	SiteID        string `query:"site_id" validate:"omitempty,max=4096"`
	Country       string `query:"country" validate:"omitempty,max=4096"`
	OS            string `query:"os" validate:"omitempty,max=4096"`
	DeviceModel   string `query:"device_model" validate:"omitempty,max=4096"`
	DeviceLang    string `query:"device_lang" validate:"omitempty,max=4096"`
	ISP           string `query:"isp" validate:"omitempty,max=4096"`
	Carrier       string `query:"carrier" validate:"omitempty,max=4096"`
	Client        string `query:"client" validate:"omitempty,max=4096"`
	ClientVersion string `query:"client_version" validate:"omitempty,max=4096"`
	DeviceType    string `query:"device_type" validate:"omitempty,max=64"`
	IPv6          string `query:"is_ipv6" validate:"omitempty,max=8"`
	Mobile        string `query:"is_mobile" validate:"omitempty,max=8"`
	Format        string `query:"format" validate:"omitempty,max=64"`
	AuctionFormat string `query:"auction_format" validate:"omitempty,max=64"`
	Payment       string `query:"payment" validate:"omitempty,max=64"`
	Page          int    `query:"page"`
	Limit         int    `query:"limit"`
}
