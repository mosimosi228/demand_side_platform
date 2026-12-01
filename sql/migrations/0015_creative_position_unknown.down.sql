UPDATE campaigns_creatives
SET positions = array_remove(positions, 0)
WHERE 0 = ANY (positions);

ALTER TABLE campaigns_creatives
    DROP CONSTRAINT IF EXISTS campaigns_creatives_positions_check;

ALTER TABLE campaigns_creatives
    ADD CONSTRAINT campaigns_creatives_positions_check
        CHECK (positions <@ ARRAY[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17]::integer[]);
