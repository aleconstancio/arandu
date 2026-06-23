-- Siren domain tables

-- Projects (organize content by product/brand)
CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT DEFAULT '',
    target_audience TEXT DEFAULT '',
    tone_of_voice TEXT DEFAULT '',
    brand_keywords TEXT DEFAULT '',
    logo_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_projects_org_name ON projects(organization_id, name);
CREATE INDEX IF NOT EXISTS idx_projects_org ON projects(organization_id);

-- Integrations (social channel connections)
CREATE TABLE IF NOT EXISTS integrations (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    provider_identifier TEXT NOT NULL,
    access_token TEXT DEFAULT '',
    refresh_token TEXT DEFAULT '',
    token_expires TIMESTAMPTZ,
    settings JSONB DEFAULT '{}',
    posting_times JSONB DEFAULT '[]',
    additional_settings JSONB DEFAULT '{}',
    nickname TEXT DEFAULT '',
    is_disabled BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_integrations_org ON integrations(organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_integrations_project ON integrations(project_id) WHERE deleted_at IS NULL;

-- Posts (social media content)
CREATE TABLE IF NOT EXISTS posts (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    integration_id UUID REFERENCES integrations(id) ON DELETE SET NULL,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    content TEXT NOT NULL DEFAULT '',
    title TEXT DEFAULT '',
    description TEXT DEFAULT '',
    settings JSONB DEFAULT '{}',
    image TEXT DEFAULT '',
    state TEXT NOT NULL DEFAULT 'QUEUE',
    "group" TEXT NOT NULL DEFAULT '',
    publish_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delay INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_posts_org ON posts(organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_integration ON posts(integration_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_project ON posts(project_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_publish_date ON posts(publish_date) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_state ON posts(state) WHERE deleted_at IS NULL;

-- Videos (AI-generated video content)
CREATE TABLE IF NOT EXISTS videos (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    post_id UUID REFERENCES posts(id) ON DELETE SET NULL,
    subject TEXT NOT NULL DEFAULT '',
    script TEXT DEFAULT '',
    status TEXT NOT NULL DEFAULT 'PENDING',
    progress INTEGER DEFAULT 0,
    output_path TEXT DEFAULT '',
    config JSONB DEFAULT '{}',
    error TEXT DEFAULT '',
    aspect_ratio VARCHAR(10) DEFAULT '9:16',
    segment_duration INTEGER DEFAULT 5,
    voice VARCHAR(100) DEFAULT 'en-US-AriaNeural',
    language VARCHAR(10) DEFAULT 'en',
    style VARCHAR(50) DEFAULT '',
    video_url TEXT DEFAULT '',
    template_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_videos_org ON videos(organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_videos_project ON videos(project_id) WHERE deleted_at IS NULL;

-- Media (uploaded files)
CREATE TABLE IF NOT EXISTS media (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    url TEXT NOT NULL,
    file_name TEXT DEFAULT '',
    mime_type TEXT DEFAULT '',
    size INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_media_org ON media(organization_id) WHERE deleted_at IS NULL;

-- Tags
CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    color TEXT DEFAULT '#000000',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_tags_org ON tags(organization_id) WHERE deleted_at IS NULL;

-- Post-Tag junction
CREATE TABLE IF NOT EXISTS posts_tags (
    post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

-- Webhooks (outbound)
CREATE TABLE IF NOT EXISTS webhooks (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    events JSONB DEFAULT '[]',
    secret TEXT DEFAULT '',
    status TEXT DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_webhooks_org ON webhooks(organization_id) WHERE deleted_at IS NULL;

-- Notifications
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    type TEXT NOT NULL DEFAULT 'info',
    title TEXT NOT NULL DEFAULT '',
    message TEXT DEFAULT '',
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notifications_org ON notifications(organization_id);
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(organization_id, is_read) WHERE is_read = false;

-- API Keys
CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    key_hash TEXT NOT NULL,
    name TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_api_keys_hash ON api_keys(key_hash);
CREATE INDEX IF NOT EXISTS idx_api_keys_org ON api_keys(organization_id);

-- Subscriptions (Stripe billing)
CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    stripe_customer_id TEXT DEFAULT '',
    stripe_subscription_id TEXT DEFAULT '',
    stripe_price_id TEXT DEFAULT '',
    status TEXT DEFAULT 'inactive',
    tier TEXT DEFAULT 'STANDARD',
    period TEXT DEFAULT 'MONTHLY',
    current_period_end TIMESTAMPTZ,
    total_channels INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscriptions_org ON subscriptions(organization_id) WHERE deleted_at IS NULL;

-- Auto Post (RSS feed monitoring)
CREATE TABLE IF NOT EXISTS auto_post (
    id UUID PRIMARY KEY,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    integrations JSONB DEFAULT '[]',
    active BOOLEAN DEFAULT true,
    last_item_guid TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_auto_post_org ON auto_post(organization_id) WHERE deleted_at IS NULL;

-- User preferences (key-value store)
CREATE TABLE IF NOT EXISTS user_preferences (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_prefs_user_key ON user_preferences(user_id, key);
