-- name: ListCampaignLists :many
SELECT campaigns.bit_id, campaign_lists.kind, campaign_lists.type, campaign_lists.value
FROM campaign_lists
JOIN campaigns ON campaigns.id = campaign_lists.campaign_id
ORDER BY campaigns.bit_id, campaign_lists.kind, campaign_lists.type, campaign_lists.value;
