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
INSERT INTO target_isps (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE
    SET name = target_isps.name
RETURNING *;

-- name: ListTargetISPs :many
SELECT * FROM target_isps
ORDER BY name;

-- name: GetOrCreateTargetCarrier :one
INSERT INTO target_carriers (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE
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
SELECT v.id, (b.name || ' ' || v.version)::text AS name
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

-- name: GetTargetISPByName :one
SELECT * FROM target_isps
WHERE name = $1;

-- name: GetTargetCarrierByName :one
SELECT * FROM target_carriers
WHERE name = $1;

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
