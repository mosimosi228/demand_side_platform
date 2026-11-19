ALTER TABLE campaigns
    ADD COLUMN owner_id uuid;

CREATE INDEX idx_campaigns_owner_id ON campaigns (owner_id);
