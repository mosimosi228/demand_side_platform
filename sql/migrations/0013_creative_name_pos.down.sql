ALTER TABLE campaigns_creatives
    DROP CONSTRAINT IF EXISTS campaigns_creatives_positions_check;

ALTER TABLE campaigns_creatives
    DROP COLUMN IF EXISTS positions,
    DROP COLUMN IF EXISTS name;
