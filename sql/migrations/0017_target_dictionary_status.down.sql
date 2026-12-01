DROP TABLE IF EXISTS target_operating_system_versions;

ALTER TABLE target_sites DROP COLUMN IF EXISTS status;
ALTER TABLE target_browser_versions DROP COLUMN IF EXISTS status;
ALTER TABLE target_device_languages DROP COLUMN IF EXISTS status;
ALTER TABLE target_device_models DROP COLUMN IF EXISTS status;
ALTER TABLE target_browsers DROP COLUMN IF EXISTS status;
ALTER TABLE target_operating_systems DROP COLUMN IF EXISTS status;

DROP INDEX IF EXISTS target_carriers_name_country_key;
ALTER TABLE target_carriers DROP COLUMN IF EXISTS country_id;
ALTER TABLE target_carriers DROP COLUMN IF EXISTS status;
ALTER TABLE target_carriers ADD CONSTRAINT target_carriers_name_key UNIQUE (name);

DROP INDEX IF EXISTS target_isps_name_country_key;
ALTER TABLE target_isps DROP COLUMN IF EXISTS country_id;
ALTER TABLE target_isps DROP COLUMN IF EXISTS status;
ALTER TABLE target_isps ADD CONSTRAINT target_isps_name_key UNIQUE (name);

ALTER TABLE target_countries DROP COLUMN IF EXISTS status;
