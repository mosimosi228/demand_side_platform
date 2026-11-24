-- name: AddAuctionUser :exec
INSERT INTO auction_users (auction_id, user_id)
VALUES ($1, $2)
ON CONFLICT (auction_id, user_id) DO NOTHING;

-- name: HasAuctionUser :one
SELECT EXISTS (
    SELECT 1 FROM auction_users
    WHERE auction_id = $1 AND user_id = $2
);

-- name: ListAuctionUsers :many
SELECT * FROM auction_users
WHERE auction_id = $1
ORDER BY created_at DESC, user_id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountAuctionUsers :one
SELECT count(*) FROM auction_users
WHERE auction_id = $1;

-- name: DeleteAuctionUser :execrows
DELETE FROM auction_users
WHERE auction_id = $1 AND user_id = $2;

-- name: DeleteAuctionUsers :exec
DELETE FROM auction_users
WHERE auction_id = $1;

-- name: ListCampaignOwnerIDsByAuction :many
SELECT DISTINCT campaigns.owner_id FROM campaigns
INNER JOIN campaigns_auctions ON campaigns_auctions.campaign_id = campaigns.id
WHERE campaigns_auctions.auction_id = $1
  AND campaigns.owner_id IS NOT NULL;

-- name: BlockCampaignsByAuctionOwner :exec
UPDATE campaigns
SET status = 'blocked',
    updated_at = NOW()
WHERE owner_id = sqlc.arg(owner_id)
  AND EXISTS (
    SELECT 1 FROM campaigns_auctions
    WHERE campaigns_auctions.campaign_id = campaigns.id
      AND campaigns_auctions.auction_id = sqlc.arg(auction_id)
  );

-- name: BlockCreativesByAuctionOwner :exec
UPDATE campaigns_creatives
SET status = 'blocked',
    updated_at = NOW()
WHERE campaign_id IN (
    SELECT campaigns.id FROM campaigns
    WHERE campaigns.owner_id = sqlc.arg(owner_id)
      AND EXISTS (
        SELECT 1 FROM campaigns_auctions
        WHERE campaigns_auctions.campaign_id = campaigns.id
          AND campaigns_auctions.auction_id = sqlc.arg(auction_id)
      )
  );
