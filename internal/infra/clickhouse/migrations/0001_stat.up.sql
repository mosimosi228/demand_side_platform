CREATE TABLE IF NOT EXISTS stat_event
(
    event_date        Date,
    event_type        Enum8('bid' = 1, 'nurl' = 2, 'show' = 3, 'click' = 4),
    user_id           String,
    campaign_id       UUID,
    creative_id       UUID,
    auction_id        UUID,
    source_id         UUID,
    site_id           UInt64,
    country_id        UInt64,
    os_id             UInt64,
    device_model_id   UInt64,
    device_lang_id    UInt64,
    isp_id            UInt64,
    carrier_id        UInt64,
    client_id         UInt64,
    client_version_id UInt64,
    device_type       UInt8,
    is_ipv6           UInt8,
    is_mobile         UInt8,
    format            Enum8('in_web' = 1, 'in_app' = 2),
    auction_format    Enum8('url' = 1, 'video' = 2, 'native' = 3, 'display' = 4),
    payment           Enum8('per_show' = 1, 'per_click' = 2),
    spend_micros      Int64
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_date)
ORDER BY (event_date, event_type, campaign_id)
TTL event_date + INTERVAL 1 DAY DELETE
SETTINGS index_granularity = 8192;

CREATE TABLE IF NOT EXISTS stat_daily
(
    event_date        Date,
    campaign_id       UUID,
    creative_id       UUID,
    auction_id        UUID,
    source_id         UUID,
    site_id           UInt64,
    country_id        UInt64,
    os_id             UInt64,
    device_model_id   UInt64,
    device_lang_id    UInt64,
    isp_id            UInt64,
    carrier_id        UInt64,
    client_id         UInt64,
    client_version_id UInt64,
    device_type       UInt8,
    is_ipv6           UInt8,
    is_mobile         UInt8,
    format            Enum8('in_web' = 1, 'in_app' = 2),
    auction_format    Enum8('url' = 1, 'video' = 2, 'native' = 3, 'display' = 4),
    payment           Enum8('per_show' = 1, 'per_click' = 2),
    bids              UInt64,
    nurls             UInt64,
    impressions       UInt64,
    clicks            UInt64,
    spend_micros      Int64
)
ENGINE = SummingMergeTree
PARTITION BY toYYYYMM(event_date)
ORDER BY (
    event_date,
    campaign_id,
    creative_id,
    auction_id,
    source_id,
    site_id,
    country_id,
    os_id,
    device_model_id,
    device_lang_id,
    isp_id,
    carrier_id,
    client_id,
    client_version_id,
    device_type,
    is_ipv6,
    is_mobile,
    format,
    auction_format,
    payment
)
TTL event_date + INTERVAL 1 YEAR DELETE
SETTINGS index_granularity = 8192;

CREATE MATERIALIZED VIEW IF NOT EXISTS stat_daily_mv TO stat_daily AS
SELECT
    event_date,
    campaign_id,
    creative_id,
    auction_id,
    source_id,
    site_id,
    country_id,
    os_id,
    device_model_id,
    device_lang_id,
    isp_id,
    carrier_id,
    client_id,
    client_version_id,
    device_type,
    is_ipv6,
    is_mobile,
    format,
    auction_format,
    payment,
    countIf(event_type = 'bid') AS bids,
    countIf(event_type = 'nurl') AS nurls,
    countIf(event_type = 'show') AS impressions,
    countIf(event_type = 'click') AS clicks,
    sum(spend_micros) AS spend_micros
FROM stat_event
GROUP BY
    event_date,
    campaign_id,
    creative_id,
    auction_id,
    source_id,
    site_id,
    country_id,
    os_id,
    device_model_id,
    device_lang_id,
    isp_id,
    carrier_id,
    client_id,
    client_version_id,
    device_type,
    is_ipv6,
    is_mobile,
    format,
    auction_format,
    payment;
