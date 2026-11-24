ALTER TABLE video_creative_settings
    DROP CONSTRAINT IF EXISTS video_creative_settings_linearity_check,
    DROP CONSTRAINT IF EXISTS video_creative_settings_placement_check;

ALTER TABLE video_creative_settings
    DROP COLUMN IF EXISTS pod_seq,
    DROP COLUMN IF EXISTS start_delay,
    DROP COLUMN IF EXISTS linearity,
    DROP COLUMN IF EXISTS placement;

DROP TABLE IF EXISTS target_browser_versions;
DROP TABLE IF EXISTS target_site_categories;
DROP TABLE IF EXISTS target_device_languages;
DROP TABLE IF EXISTS target_device_models;
DROP TABLE IF EXISTS target_browsers;
DROP TABLE IF EXISTS target_operating_systems;
DROP TABLE IF EXISTS target_carriers;
DROP TABLE IF EXISTS target_isps;
DROP TABLE IF EXISTS target_countries;
