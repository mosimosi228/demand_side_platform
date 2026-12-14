DROP INDEX IF EXISTS target_isps_name_country_key;
CREATE UNIQUE INDEX target_isps_name_country_key
    ON target_isps (name, COALESCE(country_id, 0));

DROP INDEX IF EXISTS target_carriers_name_country_key;
CREATE UNIQUE INDEX target_carriers_name_country_key
    ON target_carriers (name, COALESCE(country_id, 0));
