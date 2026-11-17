CREATE TYPE format_type AS ENUM (
    'url',
    'video',
    'native',
    'display'
);

CREATE TYPE iab_category_type AS ENUM (
    'IAB24',   -- Uncategorized
    'IAB25-3', -- Adult
    'IAB19',   -- Technology & Computing
    'IAB18',   -- Style & Fashion
    'IAB17',   -- Sports
    'IAB16',   -- Pets
    'IAB15',   -- Science
    'IAB14',   -- Society
    'IAB13',   -- Personal Finance
    'IAB12',   -- News / Weather / Information
    'IAB9',    -- Hobbies & Interests
    'IAB8',    -- Food & Drink
    'IAB7',    -- Health & Fitness
    'IAB3',    -- Business
    'IAB2'     -- Automotive
);

CREATE TYPE status_type AS ENUM (
    'active',
    'inactive',
    'blocked',
    'deleted',
    'moderated'
);

CREATE TYPE limit_type AS ENUM (
    'money_day',
    'show_day',
    'click_day',
    'money_all',
    'click_all',
    'show_all'
);

CREATE TYPE auction_type AS ENUM ('pmp', 'oa', 'pg');

CREATE TYPE creative_rotation_type AS ENUM (
    'random',
    'weight',
    'ctr_based'
);

CREATE TYPE payment_model_type AS ENUM (
    'per_show',  -- Cost per show
    'per_click'  -- Cost per click
);

CREATE TYPE tab_behavior_type AS ENUM (
    'redirect_302',      -- Редирект со статусом 302
    'intermediate_page'  -- Промежуточная страница
);

-- Как редактор принимает значение ассета. Код аукциона выбирает один из этих видов.
CREATE TYPE native_asset_kind AS ENUM (
    'title',
    'text',
    'sponsored',
    'cta',
    'rating',
    'likes',
    'downloads',
    'price',
    'sale_price',
    'phone',
    'address',
    'display_url',
    'html',
    'icon',
    'image',
    'video'
);

CREATE TABLE auctions
(
    id             uuid PRIMARY KEY               DEFAULT gen_random_uuid(),
    title          VARCHAR(255),
    format         format_type           NOT NULL DEFAULT 'video',
    type           auction_type          NOT NULL DEFAULT 'oa',
    status         status_type           NOT NULL DEFAULT 'inactive',
    floor_price    DOUBLE PRECISION      NOT NULL DEFAULT 0.0
        CONSTRAINT auctions_floor_price_check CHECK (floor_price >= 0.0),
    is_fixed_price BOOLEAN               NOT NULL DEFAULT false,
    payment_model  payment_model_type    NOT NULL DEFAULT 'per_show',
    rate_window    INTEGER               NOT NULL DEFAULT 1
        CONSTRAINT auctions_rate_window_check CHECK (rate_window >= 1),
    rate_limit     INTEGER               NOT NULL DEFAULT 500
        CONSTRAINT auctions_rate_limit_check CHECK (rate_limit >= 0),
    categories     iab_category_type[]   NOT NULL DEFAULT '{IAB25-3}',
    created_at     TIMESTAMPTZ           NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ           NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_auctions_format_active ON auctions (format, payment_model) WHERE type = 'oa' AND status = 'active';
CREATE INDEX idx_auctions_created_desc ON auctions (created_at DESC);

CREATE TABLE campaigns
(
    id                     uuid PRIMARY KEY                   DEFAULT gen_random_uuid(),
    bit_id INTEGER GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE,
    title                  VARCHAR(255),
    format                 format_type               NOT NULL DEFAULT 'video',
    status                 status_type               NOT NULL DEFAULT 'moderated',
    payment_model          payment_model_type        NOT NULL DEFAULT 'per_show',
    creative_rotation_type creative_rotation_type    NOT NULL DEFAULT 'random',
    categories             iab_category_type[]       NOT NULL DEFAULT '{IAB25-3}',
    created_at             TIMESTAMPTZ               NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ               NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_campaigns_status_format ON campaigns (status, format);
CREATE INDEX idx_campaigns_created_desc ON campaigns (created_at DESC);

CREATE TABLE campaigns_auctions
(
    auction_id  uuid NOT NULL REFERENCES auctions (id) ON DELETE CASCADE,
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    PRIMARY KEY (auction_id, campaign_id)
);

CREATE INDEX idx_campaigns_auctions_campaign_id ON campaigns_auctions (campaign_id);

CREATE TABLE campaign_limits
(
    id          uuid PRIMARY KEY     DEFAULT gen_random_uuid(),
    campaign_id uuid        NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    limit_type  limit_type  NOT NULL DEFAULT 'money_day',
    limit_value BIGINT      NOT NULL DEFAULT 0
        CONSTRAINT campaign_limits_value_check CHECK (limit_value >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (campaign_id, limit_type)
);

CREATE TABLE campaigns_creatives
(
    id          uuid PRIMARY KEY         DEFAULT gen_random_uuid(),
    campaign_id uuid            NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    status      status_type     NOT NULL DEFAULT 'moderated',
    weight      INTEGER         NOT NULL DEFAULT 1
        CONSTRAINT campaigns_creatives_weight_check CHECK (weight >= 1),
    start_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    end_at      TIMESTAMPTZ,
    target_url  TEXT            NOT NULL, -- Нужен для проверки оффера
    adomain     TEXT[]          NOT NULL DEFAULT '{}', -- Домены рекламодателя, сверяются с badv после битмапа кампаний
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    CONSTRAINT campaigns_creatives_period_check CHECK (end_at IS NULL OR end_at > start_at)
);

CREATE INDEX idx_campaigns_creatives_campaign_status ON campaigns_creatives (campaign_id, status);

-- Один видео-креатив. По vast_url запрашиваем VAST и сохраняем то, что из него достали.
CREATE TABLE video_creative_settings
(
    creative_id  uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    vast_url     TEXT    NOT NULL,
    mime_types   TEXT[]  NOT NULL DEFAULT '{}',
    duration     INTEGER
        CONSTRAINT video_creative_settings_duration_check CHECK (duration IS NULL OR duration > 0),
    width        INTEGER
        CONSTRAINT video_creative_settings_width_check CHECK (width IS NULL OR width > 0),
    height       INTEGER
        CONSTRAINT video_creative_settings_height_check CHECK (height IS NULL OR height > 0),
    skip_after   INTEGER NOT NULL DEFAULT 0
        CONSTRAINT video_creative_settings_skip_after_check CHECK (skip_after >= 0),
    redirect_url TEXT,
    is_vpaid     BOOLEAN NOT NULL DEFAULT false,
    pixels       jsonb   NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE url_creative_settings
(
    creative_id  uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    redirect_url TEXT               NOT NULL,
    tab_behavior tab_behavior_type NOT NULL
);

-- Обычный баннер: загруженная картинка или ссылка на iframe.
CREATE TABLE display_creative_settings
(
    creative_id  uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    width        INTEGER NOT NULL
        CONSTRAINT display_creative_settings_width_check CHECK (width > 0),
    height       INTEGER NOT NULL
        CONSTRAINT display_creative_settings_height_check CHECK (height > 0),
    image_url    TEXT,
    mime_type    TEXT,
    alt_text     TEXT,
    iframe_url   TEXT,
    redirect_url TEXT,
    pixels       jsonb   NOT NULL DEFAULT '{}'::jsonb,
    CONSTRAINT display_creative_settings_source_check CHECK (
        num_nonnulls(image_url, iframe_url) = 1
    ),
    CONSTRAINT display_creative_settings_banner_check CHECK (
        image_url IS NULL OR (mime_type IS NOT NULL AND redirect_url IS NOT NULL)
    )
);

-- Нативный креатив сверяется с запросом после битмапа кампаний.
CREATE TABLE native_creative_settings
(
    creative_id   uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    native_version TEXT NOT NULL DEFAULT '1.2',
    link_url      TEXT NOT NULL, -- link.url, клик по объявлению
    clicktrackers TEXT[] NOT NULL DEFAULT '{}', -- link.clicktrackers
    CONSTRAINT native_creative_settings_link_url_check CHECK (btrim(link_url) <> '')
);

-- eventtrackers. event: 1 impression, 2 viewable-mrc50, 3 viewable-mrc100, 4 viewable-video50, 500+ свои.
-- method: 1 img, 2 js, 500+ свои.
CREATE TABLE native_creative_eventtrackers
(
    id          uuid PRIMARY KEY     DEFAULT gen_random_uuid(),
    creative_id uuid        NOT NULL REFERENCES native_creative_settings (creative_id) ON DELETE CASCADE,
    event       INTEGER     NOT NULL
        CONSTRAINT native_creative_eventtrackers_event_check CHECK (event > 0),
    method      INTEGER     NOT NULL
        CONSTRAINT native_creative_eventtrackers_method_check CHECK (method > 0),
    url         TEXT        NOT NULL
        CONSTRAINT native_creative_eventtrackers_url_check CHECK (btrim(url) <> ''),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (creative_id, event, method, url)
);

-- Код < 500 — общий IAB-ассет, auction_id пустой.
-- Код >= 500 — ассет одного аукциона.
CREATE TABLE native_asset_types
(
    id         uuid PRIMARY KEY           DEFAULT gen_random_uuid(),
    auction_id uuid REFERENCES auctions (id) ON DELETE CASCADE,
    code       INTEGER           NOT NULL
        CONSTRAINT native_asset_types_code_check CHECK (code > 0),
    kind       native_asset_kind NOT NULL,
    name       TEXT              NOT NULL
        CONSTRAINT native_asset_types_name_check CHECK (btrim(name) <> ''),
    created_at TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    UNIQUE (id, kind),
    CONSTRAINT native_asset_types_scope_check CHECK (
        (code < 500 AND auction_id IS NULL) OR (code >= 500 AND auction_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX uq_native_asset_types_default
    ON native_asset_types (kind, code)
    WHERE auction_id IS NULL;

CREATE UNIQUE INDEX uq_native_asset_types_custom
    ON native_asset_types (auction_id, code)
    WHERE auction_id IS NOT NULL;

-- Дефолтные ассеты IAB Native 1.2. У title и video в спецификации нет номера типа, код 1 внутри своего kind.
INSERT INTO native_asset_types (code, kind, name)
VALUES (1, 'title', 'Заголовок'),
       (1, 'video', 'Видео'),
       (1, 'icon', 'Иконка'),
       (3, 'image', 'Основная картинка'),
       (1, 'sponsored', 'Спонсор'),
       (2, 'text', 'Описание'),
       (3, 'rating', 'Рейтинг'),
       (4, 'likes', 'Лайки'),
       (5, 'downloads', 'Скачивания'),
       (6, 'price', 'Цена'),
       (7, 'sale_price', 'Цена со скидкой'),
       (8, 'phone', 'Телефон'),
       (9, 'address', 'Адрес'),
       (10, 'text', 'Дополнительное описание'),
       (11, 'display_url', 'Отображаемая ссылка'),
       (12, 'cta', 'Кнопка');

-- Ассеты креатива. Одного типа может быть несколько, их различает position.
CREATE TABLE native_creative_assets
(
    id            uuid PRIMARY KEY           DEFAULT gen_random_uuid(),
    creative_id   uuid              NOT NULL REFERENCES native_creative_settings (creative_id) ON DELETE CASCADE,
    asset_type_id uuid              NOT NULL,
    kind          native_asset_kind NOT NULL,
    position      INTEGER           NOT NULL DEFAULT 0
        CONSTRAINT native_creative_assets_position_check CHECK (position >= 0),
    required     BOOLEAN           NOT NULL DEFAULT false, -- true: ассет обязательно попадает в ответ
    text_value    TEXT,
    number_value  NUMERIC,
    image_url     TEXT,
    image_width   INTEGER,
    image_height  INTEGER,
    mime_type     TEXT,
    vast_url      TEXT,
    created_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    FOREIGN KEY (asset_type_id, kind) REFERENCES native_asset_types (id, kind),
    UNIQUE (creative_id, asset_type_id, position),
    CONSTRAINT native_creative_assets_value_check CHECK (
        (kind IN ('title', 'text', 'sponsored', 'cta', 'price', 'sale_price', 'phone', 'address', 'display_url', 'html')
            AND text_value IS NOT NULL AND number_value IS NULL AND image_url IS NULL AND vast_url IS NULL)
        OR (kind IN ('rating', 'likes', 'downloads')
            AND number_value IS NOT NULL AND text_value IS NULL AND image_url IS NULL AND vast_url IS NULL)
        OR (kind IN ('icon', 'image')
            AND image_url IS NOT NULL AND image_width > 0 AND image_height > 0
            AND text_value IS NULL AND number_value IS NULL AND vast_url IS NULL)
        OR (kind = 'video'
            AND vast_url IS NOT NULL AND text_value IS NULL AND number_value IS NULL AND image_url IS NULL)
    )
);

-- Связь кампании с таргетом.
-- target_flag — id строки своего справочника либо 0/1 для булева таргета (0 = нет, 1 = да).
-- Справочники — отдельные таблицы в следующих миграциях.
-- (campaigns.format, dimension, target_flag, is_exclude) -> bitset[campaigns.bit_id]
CREATE TABLE campaign_targets
(
    campaign_id uuid        NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    dimension   VARCHAR(64) NOT NULL
        CONSTRAINT campaign_targets_dimension_check CHECK (dimension ~ '^[a-z][a-z0-9_]*$'),
    target_flag BIGINT      NOT NULL,
    is_exclude  BOOLEAN     NOT NULL DEFAULT false, -- false = include, true = exclude
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (campaign_id, dimension, target_flag)
);

CREATE INDEX idx_campaign_targets_bitmap_lookup
    ON campaign_targets (dimension, target_flag, is_exclude) INCLUDE (campaign_id);
