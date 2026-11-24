package campaignbits

// Keep возвращает биты кампаний аукциона, которые вернул и фильтр.
func Keep(auctionCampaigns, matchedCampaigns []uint32) []uint32 {
	if len(auctionCampaigns) == 0 || len(matchedCampaigns) == 0 {
		return nil
	}

	matched := make(map[uint32]struct{}, len(matchedCampaigns))

	for _, campaignBit := range matchedCampaigns {
		matched[campaignBit] = struct{}{}
	}

	campaignBits := make([]uint32, 0, len(auctionCampaigns))

	for _, campaignBit := range auctionCampaigns {
		if _, ok := matched[campaignBit]; ok {
			campaignBits = append(campaignBits, campaignBit)
		}
	}

	return campaignBits
}
