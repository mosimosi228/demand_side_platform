CREATE TABLE campaign_prices
(
    id          uuid PRIMARY KEY         DEFAULT gen_random_uuid(),
    campaign_id uuid             NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    site_id     text             NOT NULL,
    spot_id     text             NOT NULL DEFAULT '',
    price       double precision NOT NULL,
    created_at  timestamptz      NOT NULL DEFAULT now(),
    updated_at  timestamptz      NOT NULL DEFAULT now(),
    CONSTRAINT campaign_prices_price_check CHECK (price > 0),
    CONSTRAINT campaign_prices_site_check CHECK (site_id <> ''),
    CONSTRAINT campaign_prices_key UNIQUE (campaign_id, site_id, spot_id)
);

CREATE INDEX idx_campaign_prices_campaign ON campaign_prices (campaign_id);
