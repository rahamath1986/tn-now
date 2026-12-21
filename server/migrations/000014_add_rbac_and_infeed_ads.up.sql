-- Role-Based Access Control (admin, reviewer, reporter) & In-Feed Mobile Ads

CREATE TABLE IF NOT EXISTS cms_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(80) UNIQUE NOT NULL,
    email VARCHAR(160) NOT NULL DEFAULT '',
    display_name VARCHAR(140) NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    role VARCHAR(24) NOT NULL DEFAULT 'reporter' CHECK (role IN ('admin', 'reviewer', 'reporter')),
    district VARCHAR(120) NOT NULL DEFAULT 'Tamil Nadu',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_cms_users_role ON cms_users (role, is_active);

CREATE TABLE IF NOT EXISTS app_infeed_ads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    advertiser VARCHAR(160) NOT NULL DEFAULT 'Sponsored',
    image_url TEXT NOT NULL,
    image_width INT NOT NULL DEFAULT 1080,
    image_height INT NOT NULL DEFAULT 1920,
    aspect_preset VARCHAR(32) NOT NULL DEFAULT 'full_post',
    insert_after_position INT NOT NULL DEFAULT 2 CHECK (insert_after_position >= 1),
    repeat_every INT NOT NULL DEFAULT 0 CHECK (repeat_every >= 0),
    target_url TEXT NOT NULL DEFAULT '',
    cta_label VARCHAR(60) NOT NULL DEFAULT 'Learn More',
    district_filter VARCHAR(120) NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    impressions BIGINT NOT NULL DEFAULT 0,
    clicks BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_infeed_ads_active ON app_infeed_ads (is_active, insert_after_position ASC);
