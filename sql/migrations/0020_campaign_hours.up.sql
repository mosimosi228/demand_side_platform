CREATE TABLE user_settings
(
    user_id  uuid PRIMARY KEY,
    timezone text NOT NULL
);

CREATE TABLE campaign_hours
(
    campaign_id uuid PRIMARY KEY REFERENCES campaigns (id) ON DELETE CASCADE,
    hours       char(168) NOT NULL
);

INSERT INTO campaign_hours (campaign_id, hours)
SELECT id, repeat('1', 168)
FROM campaigns;
