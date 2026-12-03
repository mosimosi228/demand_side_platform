package request

// CampaignSchedule — недельная маска из 168 символов.
type CampaignSchedule struct {
	Hours string `json:"hours"`
}

// Profile — пояс текущего человека. Чужой id в теле не читается.
type Profile struct {
	Timezone string `json:"timezone"`
}
