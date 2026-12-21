-- App Engagement & Companion APIs (likes, dislikes, reactions, threaded comments,
-- comment likes/flags, bookmarks, reports, shares, feedback, jobs)

CREATE TABLE IF NOT EXISTS app_reactions (
    content_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    reaction VARCHAR(16) NOT NULL CHECK (reaction IN ('like', 'dislike')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (content_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_app_reactions_content ON app_reactions (content_id, reaction);

CREATE TABLE IF NOT EXISTS app_bookmarks (
    content_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (content_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_app_bookmarks_user ON app_bookmarks (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS app_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    author_name VARCHAR(120) NOT NULL DEFAULT 'TN24 Reader',
    location VARCHAR(120) NOT NULL DEFAULT '',
    parent_id UUID REFERENCES app_comments(id) ON DELETE CASCADE,
    reply_to VARCHAR(120) NOT NULL DEFAULT '',
    body TEXT NOT NULL,
    is_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_comments_content ON app_comments (content_id, created_at DESC);

CREATE TABLE IF NOT EXISTS app_comment_likes (
    comment_id UUID NOT NULL REFERENCES app_comments(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (comment_id, user_id)
);

CREATE TABLE IF NOT EXISTS app_comment_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES app_comments(id) ON DELETE CASCADE,
    reporter_id TEXT NOT NULL,
    reason VARCHAR(120) NOT NULL DEFAULT 'Abusive or spam',
    status VARCHAR(32) NOT NULL DEFAULT 'OPEN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (comment_id, reporter_id)
);
CREATE INDEX IF NOT EXISTS idx_app_comment_flags_status ON app_comment_flags (status, created_at DESC);

CREATE TABLE IF NOT EXISTS app_content_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_id TEXT NOT NULL,
    reporter_id TEXT NOT NULL,
    reason VARCHAR(160) NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'OPEN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_content_reports_status ON app_content_reports (status, created_at DESC);

CREATE TABLE IF NOT EXISTS app_content_shares (
    content_id TEXT PRIMARY KEY,
    share_count BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app_feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id TEXT NOT NULL DEFAULT 'guest',
    rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    topic VARCHAR(80) NOT NULL DEFAULT 'General',
    message TEXT NOT NULL,
    app_version VARCHAR(32) NOT NULL DEFAULT '1.0.0',
    language VARCHAR(16) NOT NULL DEFAULT 'ta',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_feedback_created ON app_feedback (created_at DESC);

CREATE TABLE IF NOT EXISTS app_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(240) NOT NULL,
    organization VARCHAR(200) NOT NULL,
    location VARCHAR(160) NOT NULL,
    district VARCHAR(120) NOT NULL DEFAULT 'Tamil Nadu',
    salary VARCHAR(120) NOT NULL DEFAULT '',
    deadline VARCHAR(120) NOT NULL DEFAULT '',
    badge VARCHAR(40) NOT NULL DEFAULT 'JOB',
    apply_url TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_app_jobs_active ON app_jobs (is_active, created_at DESC);
