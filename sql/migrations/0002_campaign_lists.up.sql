CREATE TYPE campaign_list_kind AS ENUM (
    'whitelist',
    'blacklist'
);

CREATE TYPE campaign_list_type AS ENUM (
    'ip',
    'site',
    'spot',
    'domain',
    'source'
);

CREATE TABLE sources
(
    id         uuid PRIMARY KEY         DEFAULT gen_random_uuid(),
    source_id  text            NOT NULL UNIQUE,
    name       text            NOT NULL DEFAULT '',
    status     status_type     NOT NULL DEFAULT 'moderated',
    created_at TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE TABLE campaign_lists
(
    campaign_id uuid                 NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    kind        campaign_list_kind   NOT NULL,
    type        campaign_list_type   NOT NULL,
    value       text                 NOT NULL,
    PRIMARY KEY (campaign_id, kind, type, value)
);

CREATE INDEX idx_campaign_lists_campaign ON campaign_lists (campaign_id);
