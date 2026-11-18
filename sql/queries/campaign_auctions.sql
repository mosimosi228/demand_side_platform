-- name: CreateCampaignAuction :one
INSERT INTO campaigns_auctions (auction_id, campaign_id)
VALUES ($1, $2)
RETURNING *;

-- name: GetCampaignAuction :one
SELECT * FROM campaigns_auctions
WHERE auction_id = $1 AND campaign_id = $2;

-- name: ListCampaignAuctionsByAuction :many
SELECT * FROM campaigns_auctions
WHERE auction_id = $1
ORDER BY campaign_id;

-- name: ListCampaignAuctionsByCampaign :many
SELECT * FROM campaigns_auctions
WHERE campaign_id = $1
ORDER BY auction_id;

-- name: DeleteCampaignAuction :execrows
DELETE FROM campaigns_auctions
WHERE auction_id = $1 AND campaign_id = $2;
