-- name: ListCampaignPrices :many
SELECT campaigns.bit_id, campaign_prices.campaign_id, campaign_prices.site_id, campaign_prices.spot_id, campaign_prices.price
FROM campaign_prices
JOIN campaigns ON campaigns.id = campaign_prices.campaign_id
ORDER BY campaigns.bit_id, campaign_prices.site_id, campaign_prices.spot_id;

-- name: ListCampaignPricesByCampaign :many
SELECT campaign_id, site_id, spot_id, price
FROM campaign_prices
WHERE campaign_id = $1
ORDER BY site_id, spot_id;

-- name: DeleteCampaignPricesByCampaign :exec
DELETE FROM campaign_prices
WHERE campaign_id = $1;

-- name: CreateCampaignPrice :one
INSERT INTO campaign_prices (campaign_id, site_id, spot_id, price)
VALUES ($1, $2, $3, $4)
RETURNING campaign_id, site_id, spot_id, price;
