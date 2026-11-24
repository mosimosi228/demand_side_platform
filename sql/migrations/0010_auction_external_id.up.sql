ALTER TABLE auctions
    ADD COLUMN external_id uuid;

CREATE UNIQUE INDEX idx_auctions_external_id ON auctions (external_id) WHERE external_id IS NOT NULL;
