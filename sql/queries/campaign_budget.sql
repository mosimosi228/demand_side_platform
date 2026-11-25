-- name: ListCampaignBudgets :many
SELECT campaign_id, money_day_left, money_all_left, show_day_left, show_all_left, click_day_left, click_all_left, budget_day
FROM campaign_budget;

-- name: GetCampaignBudget :one
SELECT campaign_id, money_day_left, money_all_left, show_day_left, show_all_left, click_day_left, click_all_left, budget_day
FROM campaign_budget
WHERE campaign_id = $1;

-- name: SeedCampaignBudget :exec
INSERT INTO campaign_budget (
    campaign_id, money_day_left, money_all_left, show_day_left, show_all_left, click_day_left, click_all_left, budget_day
)
SELECT
    c.id,
    (SELECT cl.limit_value * 1000000 FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'money_day'),
    (SELECT cl.limit_value * 1000000 FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'money_all'),
    (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'show_day'),
    (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'show_all'),
    (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'click_day'),
    (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = c.id AND cl.limit_type = 'click_all'),
    $1
FROM campaigns c
WHERE NOT EXISTS (SELECT 1 FROM campaign_budget b WHERE b.campaign_id = c.id);

-- name: UpsertCampaignBudget :exec
INSERT INTO campaign_budget (
    campaign_id, money_day_left, money_all_left, show_day_left, show_all_left, click_day_left, click_all_left, budget_day
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (campaign_id) DO UPDATE SET
    money_day_left = EXCLUDED.money_day_left,
    money_all_left = EXCLUDED.money_all_left,
    show_day_left = EXCLUDED.show_day_left,
    show_all_left = EXCLUDED.show_all_left,
    click_day_left = EXCLUDED.click_day_left,
    click_all_left = EXCLUDED.click_all_left,
    budget_day = EXCLUDED.budget_day;

-- name: RollBudgetDay :execrows
UPDATE campaign_budget b
SET
    money_day_left = (SELECT cl.limit_value * 1000000 FROM campaign_limits cl WHERE cl.campaign_id = b.campaign_id AND cl.limit_type = 'money_day'),
    show_day_left = (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = b.campaign_id AND cl.limit_type = 'show_day'),
    click_day_left = (SELECT cl.limit_value FROM campaign_limits cl WHERE cl.campaign_id = b.campaign_id AND cl.limit_type = 'click_day'),
    budget_day = $1
WHERE b.budget_day < $1;

-- name: GrantMoneyDay :many
UPDATE campaign_budget b
SET money_day_left = b.money_day_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.money_day_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.money_day_left IS NOT NULL AND b2.money_day_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: GrantMoneyAll :many
UPDATE campaign_budget b
SET money_all_left = b.money_all_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.money_all_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.money_all_left IS NOT NULL AND b2.money_all_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: GrantShowDay :many
UPDATE campaign_budget b
SET show_day_left = b.show_day_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.show_day_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.show_day_left IS NOT NULL AND b2.show_day_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: GrantShowAll :many
UPDATE campaign_budget b
SET show_all_left = b.show_all_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.show_all_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.show_all_left IS NOT NULL AND b2.show_all_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: GrantClickDay :many
UPDATE campaign_budget b
SET click_day_left = b.click_day_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.click_day_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.click_day_left IS NOT NULL AND b2.click_day_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: GrantClickAll :many
UPDATE campaign_budget b
SET click_all_left = b.click_all_left - s.take
FROM (
    SELECT a.id, LEAST(a.take, b2.click_all_left) AS take
    FROM (
        SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS take
    ) a
    JOIN campaign_budget b2 ON b2.campaign_id = a.id
    WHERE a.take > 0 AND b2.click_all_left IS NOT NULL AND b2.click_all_left > 0
) s
WHERE b.campaign_id = s.id
RETURNING b.campaign_id, s.take;

-- name: ReturnMoneyDay :exec
UPDATE campaign_budget b
SET money_day_left = b.money_day_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.money_day_left IS NOT NULL AND x.amt > 0;

-- name: ReturnMoneyAll :exec
UPDATE campaign_budget b
SET money_all_left = b.money_all_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.money_all_left IS NOT NULL AND x.amt > 0;

-- name: ReturnShowDay :exec
UPDATE campaign_budget b
SET show_day_left = b.show_day_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.show_day_left IS NOT NULL AND x.amt > 0;

-- name: ReturnShowAll :exec
UPDATE campaign_budget b
SET show_all_left = b.show_all_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.show_all_left IS NOT NULL AND x.amt > 0;

-- name: ReturnClickDay :exec
UPDATE campaign_budget b
SET click_day_left = b.click_day_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.click_day_left IS NOT NULL AND x.amt > 0;

-- name: ReturnClickAll :exec
UPDATE campaign_budget b
SET click_all_left = b.click_all_left + x.amt
FROM (
    SELECT unnest($1::uuid[]) AS id, unnest($2::bigint[]) AS amt
) x
WHERE b.campaign_id = x.id AND b.click_all_left IS NOT NULL AND x.amt > 0;
