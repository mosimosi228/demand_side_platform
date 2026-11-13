CREATE TYPE format_type AS ENUM (
    'url',
    'video',
    'native',
    'display'
);

CREATE TYPE sub_format_type AS ENUM (
    'url_redirect', -- Редирестит со статусом 302
    'url_html',  -- Редирестит через html страницу
    'video_vast', -- Видео через враппер переводит на настройки креатива для враппера
    'video_media_file', -- Видео через медиафайл переводит на настройки креатива для медиафайла
    'native', -- Дефолтный нетив
    'native_multi', -- Несколько кративов отображаются
    'display' -- Обычный баннер
    'display_vast' -- Баннер через враппер
    'display_iframe' -- Баннер через ссылку ифрейм
);

CREATE TYPE iab_category_type AS ENUM (
    'IAB24', -- Uncategorized
    'IAB25-3', -- Adult
    'IAB19', -- Technology & Computing
    'IAB18', -- Style & Fashion
    'IAB17', -- Sports
    'IAB16', -- Pets
    'IAB15', -- Science
    'IAB14', -- Society
    'IAB13', -- Personal Finance
    'IAB12', -- News / Weather / Information
    'IAB9', -- Hobbies & Interests
    'IAB8', -- Food & Drink
    'IAB7', -- Health & Fitness
    'IAB3', -- Business
    'IAB2' -- Automotive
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

CREATE TYPE auction_type AS ENUM ('pmp','oa','pg');

CREATE TYPE creative_rotation_type AS ENUM (
    'random',
    'weight',
    'ctr_based'
);

CREATE TYPE payment_model_type AS ENUM (
    'per_show', -- Cost per show
    'per_click' -- Cost per click
);


CREATE TABLE tab_behavior_type AS ENUM (
    'tab_under',
    'tab_up',
    'pop_up',
    'pop_under'
);

CREATE TABLE auctions
(
    id             uuid PRIMARY KEY            DEFAULT gen_random_uuid(),
    title          VARCHAR(255),
    format         format_type        NOT NULL DEFAULT 'video',
    type           auction_type       NOT NULL DEFAULT 'oa',
    status         status_type        NOT NULL DEFAULT 'inactive',
    floor_price    DOUBLE PRECISION   NOT NULL DEFAULT 0.0,
    is_fixed_price boolean            NOT NULL DEFAULT false,
    payment_model  payment_model_type NOT NULL DEFAULT 'per_show',
    rate_window    INTEGER            NOT NULL DEFAULT 1
        CONSTRAINT auctions_rate_window_check CHECK (rate_window >= 1),
    rate_limit     INTEGER            NOT NULL DEFAULT 500
        CONSTRAINT auctions_rate_limit_check CHECK (rate_limit >= 0),
    categories     iab_category_type[] default '{IAB25-3}',
    created_at     timestamptz        NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_auctions_format_active ON auctions (status, format, payment_model) WHERE type = 'oa' and status = 'active';
CREATE INDEX idx_auctions_created_desc ON auctions (created_at DESC);

CREATE TABLE campaigns
(
    id                     uuid PRIMARY KEY                DEFAULT gen_random_uuid(),
    title                  VARCHAR(255),
    format                 format_type            NOT NULL DEFAULT 'video',
    status                 status_type            NOT NULL DEFAULT 'moderated',
    payment_model          payment_model_type     NOT NULL DEFAULT 'per_show',
    creative_rotation_type creative_rotation_type NOT NULL DEFAULT 'random',
    categories             iab_category_type[] default '{IAB25-3}',
    created_at             timestamptz            NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ            NOT NULL DEFAULT NOW()
);

CREATE TABLE campaigns_auctions
(
    auction_id  uuid NOT NULL REFERENCES auctions (id) ON DELETE CASCADE,
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    UNIQUE (auction_id, campaign_id)
)

CREATE TABLE campaign_limits
(
    id          uuid PRIMARY KEY     DEFAULT gen_random_uuid(),
    campaign_id uuid        NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    limit_type  limit_type  NOT NULL 'money_day',
    limit_value INTEGER     NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (campaign_id, limit_type)
);

CREATE TABLE campaigns_creatives
(
    id          uuid PRIMARY KEY     DEFAULT gen_random_uuid(),
    campaign_id uuid        NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    status      status_type NOT NULL DEFAULT 'moderated',
    sub_format
    weight      int         NOT NULL DEFAULT 1,
    start_at    timestamptz NOT NULL DEFAULT now(),
    end_at      timestamptz NOT NULL DEFAULT now(),
    target_url   TEXT NOT NULL, -- Нужен для проверки оффера
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE video_creative_settings
(
    creative_id uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    redirect_url       TEXT,
    is_vpaid           BOOLEAN NOT NULL DEFAULT false,
    is_vast_tag        BOOLEAN NOT NULL DEFAULT false,
    pixels             jsonb NOT NULL DEFAULT '{}'::jsonb,
    url  TEXT NOT NULL,
    mime_type,
    duration,
    width,
    height,
    skip_after,
    redirect_url,
);

CREATE TABLE vast_tag_creative_settings
(
    creative_id uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    redirect_url       TEXT,
    is_vpaid           BOOLEAN NOT NULL DEFAULT false,
    is_vast_tag        BOOLEAN NOT NULL DEFAULT false,
    pixels             jsonb NOT NULL DEFAULT '{}'::jsonb,
    url  TEXT NOT NULL
        mime_type — video/mp4 и т. д.
        duration — длительность
        width, height — разрешение
        skip_after — время до возможности пропуска
        redirect_url — ссылка перехода
);

CREATE TABLE url_creative_settings
(
    creative_id uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
    tab_behavior tab_behavior_type[] NOT NULL DEFAULT '{tab_under,tab_up,pop_up,pop_under}',
    redirect_url TEXT NOT NULL,
);

CREATE TABLE display_creative_settings (
    creative_id uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,

);

CREATE TABLE native_creative_settings (
    creative_id uuid PRIMARY KEY REFERENCES campaigns_creatives (id) ON DELETE CASCADE,
);
