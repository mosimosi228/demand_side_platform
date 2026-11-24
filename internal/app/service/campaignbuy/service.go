package campaignbuy

import (
	"context"

	"ad-network/demand/internal/app/service/campaignbuy/pipeline"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
)

// Run loads the campaign, then walks the buy pipeline.
// The pipeline steps are registered by pipeline.init, not here.
func Run(ctx context.Context, id uuid.UUID) (pipeline.Result, error) {
	if _, err := db.Q.GetCampaign(ctx, id); err != nil {
		return pipeline.Result{}, db.MapRead(err)
	}
	return pipeline.Run(ctx, id)
}
