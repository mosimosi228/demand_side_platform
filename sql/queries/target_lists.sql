-- name: GetOrCreateTargetCountry :one
INSERT INTO target_countries (code, name)
VALUES ($1, $2)
ON CONFLICT (code) DO UPDATE
    SET code = target_countries.code
RETURNING *;

-- name: ListTargetCountries :many
SELECT * FROM target_countries
ORDER BY name, code;

-- name: GetOrCreateTargetISP :one
INSERT INTO target_isps (name, country_id)
VALUES ($1, $2)
ON CONFLICT (name, COALESCE(country_id, 0)) DO UPDATE
    SET name = target_isps.name
RETURNING *;

-- name: ListTargetISPs :many
SELECT * FROM target_isps
ORDER BY name;

-- name: GetOrCreateTargetCarrier :one
INSERT INTO target_carriers (name, country_id)
VALUES ($1, $2)
ON CONFLICT (name, COALESCE(country_id, 0)) DO UPDATE
    SET name = target_carriers.name
RETURNING *;

-- name: ListTargetCarriers :many
SELECT * FROM target_carriers
ORDER BY name;

-- name: GetOrCreateTargetOperatingSystem :one
INSERT INTO target_operating_systems (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE
    SET name = target_operating_systems.name
RETURNING *;

-- name: ListTargetOperatingSystems :many
SELECT * FROM target_operating_systems
ORDER BY name;

-- name: GetOrCreateTargetBrowser :one
INSERT INTO target_browsers (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE
    SET name = target_browsers.name
RETURNING *;

-- name: ClaimTargetBrowser :one
-- name — имя с суффиксом, base — бренд без суффикса.
-- Сначала готовая строка, иначе старая строка без суффикса забирается с тем же id, иначе создаётся новая.
WITH existing AS (
    SELECT * FROM target_browsers
    WHERE target_browsers.name = sqlc.arg(name)
),
renamed AS (
    UPDATE target_browsers
    SET name = sqlc.arg(name)
    WHERE target_browsers.name = sqlc.arg(base)
      AND NOT EXISTS (SELECT 1 FROM existing)
    RETURNING *
),
inserted AS (
    INSERT INTO target_browsers AS browsers (name)
    SELECT sqlc.arg(name)
    WHERE NOT EXISTS (SELECT 1 FROM existing)
      AND NOT EXISTS (SELECT 1 FROM renamed)
    ON CONFLICT (name) DO UPDATE
        SET name = browsers.name
    RETURNING *
)
SELECT * FROM existing
UNION ALL
SELECT * FROM renamed
UNION ALL
SELECT * FROM inserted
LIMIT 1;

-- name: ListTargetBrowsers :many
SELECT * FROM target_browsers
ORDER BY name;

-- name: GetOrCreateTargetDeviceModel :one
INSERT INTO target_device_models (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE
    SET name = target_device_models.name
RETURNING *;

-- name: ListTargetDeviceModels :many
SELECT * FROM target_device_models
ORDER BY name;

-- name: GetOrCreateTargetDeviceLanguage :one
INSERT INTO target_device_languages (code, name)
VALUES ($1, $2)
ON CONFLICT (code) DO UPDATE
    SET code = target_device_languages.code
RETURNING *;

-- name: ListTargetDeviceLanguages :many
SELECT * FROM target_device_languages
ORDER BY name, code;

-- name: GetOrCreateTargetBrowserVersion :one
INSERT INTO target_browser_versions (browser_id, version)
VALUES ($1, $2)
ON CONFLICT (browser_id, version) DO UPDATE
    SET version = target_browser_versions.version
RETURNING *;

-- name: ListTargetBrowserVersions :many
SELECT v.id, (b.name || ' ' || v.version)::text AS name, v.browser_id, v.status
FROM target_browser_versions v
JOIN target_browsers b ON b.id = v.browser_id
ORDER BY b.name, v.version;

-- name: ListTargetBrowserVersionDetails :many
SELECT v.id, v.browser_id, b.name AS browser_name, v.version
FROM target_browser_versions v
JOIN target_browsers b ON b.id = v.browser_id
ORDER BY b.name, v.version;

-- name: GetOrCreateTargetSite :one
INSERT INTO target_sites (value)
VALUES ($1)
ON CONFLICT (value) DO UPDATE
    SET value = target_sites.value
RETURNING *;

-- name: GetTargetSiteByValue :one
SELECT * FROM target_sites
WHERE value = $1;

-- name: ListTargetSites :many
SELECT * FROM target_sites
ORDER BY value;

-- name: GetTargetCountryByCode :one
SELECT * FROM target_countries
WHERE code = $1;

-- name: GetTargetISP :one
SELECT * FROM target_isps
WHERE name = $1
  AND country_id IS NOT DISTINCT FROM $2;

-- name: GetTargetCarrier :one
SELECT * FROM target_carriers
WHERE name = $1
  AND country_id IS NOT DISTINCT FROM $2;

-- name: GetTargetOperatingSystemByName :one
SELECT * FROM target_operating_systems
WHERE name = $1;

-- name: GetTargetBrowserByName :one
SELECT * FROM target_browsers
WHERE name = $1;

-- name: GetTargetDeviceModelByName :one
SELECT * FROM target_device_models
WHERE name = $1;

-- name: GetTargetDeviceLanguageByCode :one
SELECT * FROM target_device_languages
WHERE code = $1;

-- name: GetTargetBrowserVersion :one
SELECT * FROM target_browser_versions
WHERE browser_id = $1 AND version = $2;

-- name: SearchTargetCountries :many
SELECT * FROM target_countries
WHERE (
    sqlc.arg(q)::text = ''
    OR code ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY code, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetCountries :one
SELECT count(*) FROM target_countries
WHERE (
    sqlc.arg(q)::text = ''
    OR code ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: UpdateTargetCountryName :one
UPDATE target_countries
SET name = $2
WHERE id = $1
RETURNING *;

-- name: SearchTargetISPs :many
SELECT i.id, i.name, COALESCE(c.code, '')::text AS code, i.status
FROM target_isps i
LEFT JOIN target_countries c ON c.id = i.country_id
WHERE (
    sqlc.arg(q)::text = ''
    OR i.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR COALESCE(c.code, '') ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(country_id)::bigint IS NULL
    OR i.country_id = sqlc.narg(country_id)
)
ORDER BY c.code NULLS FIRST, i.name, i.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetISPs :one
SELECT count(*)
FROM target_isps i
LEFT JOIN target_countries c ON c.id = i.country_id
WHERE (
    sqlc.arg(q)::text = ''
    OR i.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR COALESCE(c.code, '') ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(country_id)::bigint IS NULL
    OR i.country_id = sqlc.narg(country_id)
);

-- name: SearchTargetCarriers :many
SELECT i.id, i.name, COALESCE(c.code, '')::text AS code, i.status
FROM target_carriers i
LEFT JOIN target_countries c ON c.id = i.country_id
WHERE (
    sqlc.arg(q)::text = ''
    OR i.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR COALESCE(c.code, '') ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(country_id)::bigint IS NULL
    OR i.country_id = sqlc.narg(country_id)
)
ORDER BY c.code NULLS FIRST, i.name, i.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetCarriers :one
SELECT count(*)
FROM target_carriers i
LEFT JOIN target_countries c ON c.id = i.country_id
WHERE (
    sqlc.arg(q)::text = ''
    OR i.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR COALESCE(c.code, '') ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(country_id)::bigint IS NULL
    OR i.country_id = sqlc.narg(country_id)
);

-- name: SearchTargetOperatingSystems :many
SELECT * FROM target_operating_systems
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY name, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetOperatingSystems :one
SELECT count(*) FROM target_operating_systems
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: SearchTargetBrowsers :many
SELECT * FROM target_browsers
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY name, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetBrowsers :one
SELECT count(*) FROM target_browsers
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: SearchTargetDeviceModels :many
SELECT * FROM target_device_models
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY name, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetDeviceModels :one
SELECT count(*) FROM target_device_models
WHERE (
    sqlc.arg(q)::text = ''
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: SearchTargetDeviceLanguages :many
SELECT * FROM target_device_languages
WHERE (
    sqlc.arg(q)::text = ''
    OR code ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY code, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetDeviceLanguages :one
SELECT count(*) FROM target_device_languages
WHERE (
    sqlc.arg(q)::text = ''
    OR code ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: UpdateTargetDeviceLanguageName :one
UPDATE target_device_languages
SET name = $2
WHERE id = $1
RETURNING *;

-- name: SearchTargetBrowserVersions :many
SELECT v.id, b.name AS browser, v.version, v.status
FROM target_browser_versions v
JOIN target_browsers b ON b.id = v.browser_id
WHERE (
    sqlc.arg(q)::text = ''
    OR b.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR v.version ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(browser_id)::bigint IS NULL
    OR v.browser_id = sqlc.narg(browser_id)
)
ORDER BY b.name, v.version, v.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetBrowserVersions :one
SELECT count(*)
FROM target_browser_versions v
JOIN target_browsers b ON b.id = v.browser_id
WHERE (
    sqlc.arg(q)::text = ''
    OR b.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR v.version ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(browser_id)::bigint IS NULL
    OR v.browser_id = sqlc.narg(browser_id)
);

-- name: SearchTargetSites :many
SELECT * FROM target_sites
WHERE (
    sqlc.arg(q)::text = ''
    OR value ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
ORDER BY value, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetSites :one
SELECT count(*) FROM target_sites
WHERE (
    sqlc.arg(q)::text = ''
    OR value ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
);

-- name: GetOrCreateTargetOperatingSystemVersion :one
INSERT INTO target_operating_system_versions (os_id, version)
VALUES ($1, $2)
ON CONFLICT (os_id, version) DO UPDATE
    SET version = target_operating_system_versions.version
RETURNING *;

-- name: GetTargetOperatingSystemVersion :one
SELECT * FROM target_operating_system_versions
WHERE os_id = $1 AND version = $2;

-- name: ListTargetOperatingSystemVersions :many
SELECT v.id, (o.name || ' ' || v.version)::text AS name, v.os_id, v.status
FROM target_operating_system_versions v
JOIN target_operating_systems o ON o.id = v.os_id
ORDER BY o.name, v.version;

-- name: SearchTargetOperatingSystemVersions :many
SELECT v.id, o.name AS os, v.version, v.status
FROM target_operating_system_versions v
JOIN target_operating_systems o ON o.id = v.os_id
WHERE (
    sqlc.arg(q)::text = ''
    OR o.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR v.version ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(os_id)::bigint IS NULL
    OR v.os_id = sqlc.narg(os_id)
)
ORDER BY o.name, v.version, v.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountTargetOperatingSystemVersions :one
SELECT count(*)
FROM target_operating_system_versions v
JOIN target_operating_systems o ON o.id = v.os_id
WHERE (
    sqlc.arg(q)::text = ''
    OR o.name ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
    OR v.version ILIKE '%' || sqlc.arg(q) || '%' ESCAPE '\'
)
AND (
    sqlc.narg(os_id)::bigint IS NULL
    OR v.os_id = sqlc.narg(os_id)
);

-- name: UpdateTargetCountryStatus :one
UPDATE target_countries SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetISPStatus :one
UPDATE target_isps SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetCarrierStatus :one
UPDATE target_carriers SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetOperatingSystemStatus :one
UPDATE target_operating_systems SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetBrowserStatus :one
UPDATE target_browsers SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetDeviceModelStatus :one
UPDATE target_device_models SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetDeviceLanguageStatus :one
UPDATE target_device_languages SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetBrowserVersionStatus :one
UPDATE target_browser_versions SET status = $2 WHERE id = $1 RETURNING *;

-- name: UpdateTargetOperatingSystemVersionStatus :one
UPDATE target_operating_system_versions SET status = $2 WHERE id = $1 RETURNING *;

-- name: DeleteTargetCountry :one
DELETE FROM target_countries WHERE id = $1 RETURNING *;

-- name: DeleteTargetISP :one
DELETE FROM target_isps WHERE id = $1 RETURNING *;

-- name: DeleteTargetCarrier :one
DELETE FROM target_carriers WHERE id = $1 RETURNING *;

-- name: DeleteTargetOperatingSystem :one
DELETE FROM target_operating_systems WHERE id = $1 RETURNING *;

-- name: DeleteTargetOperatingSystemVersion :one
DELETE FROM target_operating_system_versions WHERE id = $1 RETURNING *;

-- name: DeleteTargetBrowser :one
DELETE FROM target_browsers WHERE id = $1 RETURNING *;

-- name: DeleteTargetBrowserVersion :one
DELETE FROM target_browser_versions WHERE id = $1 RETURNING *;

-- name: DeleteTargetDeviceModel :one
DELETE FROM target_device_models WHERE id = $1 RETURNING *;

-- name: DeleteTargetDeviceLanguage :one
DELETE FROM target_device_languages WHERE id = $1 RETURNING *;
