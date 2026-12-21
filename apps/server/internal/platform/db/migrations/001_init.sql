-- Qel v1 Vault, Dreaming, Briefs, and Chat Schema.
-- Hindsight owns its own memory bank tables in its separate database.

CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS vault_objects (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT 'owner',
    sha256 TEXT NOT NULL,
    modality TEXT NOT NULL,
    origin_surface TEXT NOT NULL DEFAULT 'api',

    title TEXT NOT NULL DEFAULT '',
    raw_text TEXT NOT NULL DEFAULT '',
    extracted_text TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL DEFAULT '',

    storage_key TEXT NOT NULL DEFAULT '',
    content_type TEXT NOT NULL DEFAULT '',
    size_bytes BIGINT NOT NULL DEFAULT 0,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    processing_status TEXT NOT NULL DEFAULT 'pending',
    processing_error TEXT NOT NULL DEFAULT '',

    dream_status TEXT NOT NULL DEFAULT 'pending',
    dreamed_at TIMESTAMPTZ,

    ingested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(raw_text, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(extracted_text, '')), 'C')
    ) STORED
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_vault_objects_user_sha256
    ON vault_objects (user_id, sha256);

CREATE INDEX IF NOT EXISTS idx_vault_objects_processing
    ON vault_objects (processing_status, ingested_at ASC);

CREATE INDEX IF NOT EXISTS idx_vault_objects_dreaming
    ON vault_objects (user_id, processing_status, dream_status, recorded_at ASC);

CREATE INDEX IF NOT EXISTS idx_vault_objects_recorded
    ON vault_objects (user_id, recorded_at DESC);

CREATE INDEX IF NOT EXISTS idx_vault_objects_search
    ON vault_objects USING GIN (search_vector);

CREATE TABLE IF NOT EXISTS briefs (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT 'owner',
    kind TEXT NOT NULL DEFAULT 'dream_brief',
    title TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    body_markdown TEXT NOT NULL,
    source_object_ids UUID[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_briefs_user_created
    ON briefs (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS dream_runs (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT 'owner',
    status TEXT NOT NULL,
    objects_processed INT NOT NULL DEFAULT 0,
    facts_retained INT NOT NULL DEFAULT 0,
    brief_id UUID REFERENCES briefs(id) ON DELETE SET NULL,
    error TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_dream_runs_user_started
    ON dream_runs (user_id, started_at DESC);

CREATE TABLE IF NOT EXISTS conversations (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT 'owner',
    title TEXT NOT NULL DEFAULT 'New conversation',
    last_message_preview TEXT NOT NULL DEFAULT '',
    last_dreamed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_conversations_user_updated
    ON conversations (user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS messages (
    id UUID PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    citations JSONB NOT NULL DEFAULT '[]'::jsonb,
    recalled_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_created
    ON messages (conversation_id, created_at ASC);
