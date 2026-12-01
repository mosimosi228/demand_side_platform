ALTER TABLE campaigns_creatives
    ADD COLUMN ctr DOUBLE PRECISION NOT NULL DEFAULT 0.01
        CONSTRAINT campaigns_creatives_ctr_check CHECK (ctr >= 0);
