DROP INDEX IF EXISTS idx_auctions_external_id;
ALTER TABLE auctions DROP COLUMN IF EXISTS external_id;
