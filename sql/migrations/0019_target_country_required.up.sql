-- Именованный ISP и оператор требуют страну. Unknown — одна общая строка без страны.
DELETE FROM target_isps
WHERE country_id IS NULL AND name <> 'Unknown';

DELETE FROM target_carriers
WHERE country_id IS NULL AND name <> 'Unknown';

INSERT INTO target_isps (name, country_id, status)
SELECT 'Unknown', NULL, 'active'
WHERE NOT EXISTS (
    SELECT 1 FROM target_isps WHERE name = 'Unknown' AND country_id IS NULL
);

INSERT INTO target_carriers (name, country_id, status)
SELECT 'Unknown', NULL, 'active'
WHERE NOT EXISTS (
    SELECT 1 FROM target_carriers WHERE name = 'Unknown' AND country_id IS NULL
);

ALTER TABLE target_isps
    ADD CONSTRAINT target_isps_country_required
        CHECK (country_id IS NOT NULL OR name = 'Unknown');

ALTER TABLE target_carriers
    ADD CONSTRAINT target_carriers_country_required
        CHECK (country_id IS NOT NULL OR name = 'Unknown');
