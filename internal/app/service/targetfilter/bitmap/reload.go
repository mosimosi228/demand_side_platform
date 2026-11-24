package targetfilter

import (
	"context"

	auctionfilter "ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
)

// Reload loads all campaigns and their targets from PostgreSQL and swaps the live target filter.
func Reload(ctx context.Context) error {
	if db.Q == nil {
		auctionfilter.SetCampaignTargetFilter(&CampaignTargetFilter{})
		return nil
	}

	campaigns, err := db.Q.ListAllCampaigns(ctx)
	if err != nil {
		return err
	}

	targets, err := db.Q.ListCampaignTargets(ctx)
	if err != nil {
		return err
	}

	bits := make([]domain.CampaignBit, 0, len(campaigns))
	for _, row := range campaigns {
		if row == nil || row.BitID < 0 {
			continue
		}
		bits = append(bits, domain.CampaignBit{
			BitID:  uint32(row.BitID),
			Format: string(row.Format),
		})
	}

	targetRows := make([]domain.CampaignTarget, 0, len(targets))
	for _, row := range targets {
		if row == nil || row.BitID < 0 || row.TargetFlag < 0 {
			continue
		}
		targetRows = append(targetRows, domain.CampaignTarget{
			BitID:      uint32(row.BitID),
			Dimension:  row.Dimension,
			TargetFlag: uint64(row.TargetFlag),
			IsExclude:  row.IsExclude,
		})
	}

	next := &CampaignTargetFilter{}
	next.Init(bits, targetRows)
	auctionfilter.SetCampaignTargetFilter(next)
	return nil
}
