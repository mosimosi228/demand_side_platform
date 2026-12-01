ALTER TABLE campaigns_creatives
    ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS positions INTEGER[] NOT NULL DEFAULT '{}';

ALTER TABLE campaigns_creatives
    DROP CONSTRAINT IF EXISTS campaigns_creatives_positions_check;

ALTER TABLE campaigns_creatives
    ADD CONSTRAINT campaigns_creatives_positions_check
        CHECK (positions <@ ARRAY[1, 2, 3, 4, 5, 6, 7]::integer[]);
