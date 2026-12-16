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

-- name: CampaignHasActiveAuction :one
SELECT EXISTS (
    SELECT 1
    FROM campaigns_auctions AS ca
    JOIN auctions AS a ON a.id = ca.auction_id
    WHERE ca.campaign_id = $1
      AND a.status = 'active'
);

-- name: CampaignClearsActiveAuctionFloor :one
SELECT EXISTS (
    SELECT 1
    FROM campaigns_auctions AS ca
    JOIN auctions AS a ON a.id = ca.auction_id
    JOIN campaigns AS c ON c.id = ca.campaign_id
    WHERE ca.campaign_id = $1
      AND a.status = 'active'
      AND c.cpm >= 0.001
      AND c.cpm >= a.floor_price
);

-- name: DeleteCampaignAuction :execrows
DELETE FROM campaigns_auctions
WHERE auction_id = $1 AND campaign_id = $2;

-- name: DeleteMismatchedCampaignAuctions :many
DELETE FROM campaigns_auctions AS ca
USING auctions AS a, campaigns AS c
WHERE ca.campaign_id = $1
  AND c.id = ca.campaign_id
  AND a.id = ca.auction_id
  AND (a.format <> c.format OR a.payment_model <> c.payment_model)
RETURNING ca.auction_id;
