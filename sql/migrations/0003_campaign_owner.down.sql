DROP INDEX IF EXISTS idx_campaigns_owner_id;

ALTER TABLE campaigns
    DROP COLUMN owner_id;
