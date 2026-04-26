-- AI&I Database Schema
-- Cognitive Journal for Human-AI Collaboration
--
-- Following Ovasabi database practices:
-- - PostgreSQL 16 + pgvector
-- - BIGSERIAL primary keys + UUID public_ids
-- - TIMESTAMPTZ for all temporal columns
-- - Explicit indexes on query predicates

-- ═══════════════════════════════════════════════════════════════════════════════
-- EXTENSIONS
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "vector";

-- ═══════════════════════════════════════════════════════════════════════════════
-- USERS
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE journal_users (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),

    -- Identity
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(100),
    password_hash TEXT,

    -- Cognitive baseline
    csi_score DECIMAL(5,2) DEFAULT 50.00,
    reflection_streak INTEGER DEFAULT 0,
    total_sessions INTEGER DEFAULT 0,
    total_entries INTEGER DEFAULT 0,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_users_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_users_email_unique UNIQUE (email)
);

CREATE INDEX idx_journal_users_email ON journal_users(email);

-- ═══════════════════════════════════════════════════════════════════════════════
-- USER ROLES
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE user_roles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    description TEXT,
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT user_roles_name_unique UNIQUE (name)
);

-- Insert default roles
INSERT INTO user_roles (name, description, is_system) VALUES
    ('admin', 'System administrator with full access', TRUE),
    ('user', 'Standard user with personal workspace', TRUE),
    ('guest', 'Limited guest access', TRUE);

-- Add role reference to users
ALTER TABLE journal_users
    ADD COLUMN role_id BIGINT REFERENCES user_roles(id) DEFAULT 2,
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'active',
    ADD COLUMN email_verified_at TIMESTAMPTZ,
    ADD COLUMN last_login_at TIMESTAMPTZ,
    ADD CONSTRAINT journal_users_status_check CHECK (status IN ('active', 'suspended', 'deleted'));

CREATE INDEX idx_journal_users_role ON journal_users(role_id);
CREATE INDEX idx_journal_users_status ON journal_users(status);

-- ═══════════════════════════════════════════════════════════════════════════════
-- USER API KEYS
-- Users can store their own API keys for Anthropic, OpenAI, etc.
-- Keys are encrypted at rest using pgcrypto
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE user_api_keys (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Provider identification
    provider VARCHAR(50) NOT NULL,  -- 'anthropic', 'openai', 'custom'
    key_name VARCHAR(100),          -- User-friendly name

    -- Encrypted key storage (using pgcrypto)
    -- Store as encrypted blob, decrypt at runtime with app-level key
    encrypted_key BYTEA NOT NULL,
    key_hint VARCHAR(20),           -- Last 4 chars for identification

    -- Usage tracking
    last_used_at TIMESTAMPTZ,
    usage_count INTEGER DEFAULT 0,

    -- Status
    is_active BOOLEAN DEFAULT TRUE,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT user_api_keys_provider_check CHECK (provider IN ('anthropic', 'openai', 'custom')),
    CONSTRAINT user_api_keys_user_provider_unique UNIQUE (user_id, provider, key_name)
);

CREATE INDEX idx_user_api_keys_user ON user_api_keys(user_id);
CREATE INDEX idx_user_api_keys_provider ON user_api_keys(user_id, provider) WHERE is_active = TRUE;

-- ═══════════════════════════════════════════════════════════════════════════════
-- PASSWORD RESET TOKENS
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE password_reset_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Token is stored as SHA256 hash for security
    token_hash TEXT NOT NULL,

    -- Expiry and usage
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT password_reset_tokens_hash_unique UNIQUE (token_hash)
);

CREATE INDEX idx_password_reset_tokens_user ON password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_tokens_expires ON password_reset_tokens(expires_at) WHERE used_at IS NULL;

-- ═══════════════════════════════════════════════════════════════════════════════
-- REFRESH TOKENS (for JWT refresh token tracking)
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Token identification
    token_hash TEXT NOT NULL,
    device_info TEXT,
    ip_address INET,

    -- Expiry and revocation
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,

    CONSTRAINT refresh_tokens_hash_unique UNIQUE (token_hash)
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_expires ON refresh_tokens(expires_at) WHERE revoked_at IS NULL;

-- ═══════════════════════════════════════════════════════════════════════════════
-- SESSIONS
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE journal_sessions (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Session metadata
    title VARCHAR(255),
    purpose TEXT,
    session_type VARCHAR(50) NOT NULL DEFAULT 'exploration',

    -- Status
    status VARCHAR(20) NOT NULL DEFAULT 'active',

    -- Cognitive metrics (computed)
    baseline_captured BOOLEAN DEFAULT FALSE,
    challenge_count INTEGER DEFAULT 0,
    reflection_count INTEGER DEFAULT 0,
    ai_response_count INTEGER DEFAULT 0,
    ai_response_modified_count INTEGER DEFAULT 0,
    acceptance_rate DECIMAL(5,4),

    -- Arena state (for zero-copy memory)
    arena_snapshot BYTEA,
    arena_cwf_cache TEXT,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at TIMESTAMPTZ,

    CONSTRAINT journal_sessions_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_sessions_status_check CHECK (status IN ('active', 'closed', 'archived')),
    CONSTRAINT journal_sessions_type_check CHECK (session_type IN ('exploration', 'analysis', 'creation', 'review', 'learning'))
);

CREATE INDEX idx_journal_sessions_user_id ON journal_sessions(user_id);
CREATE INDEX idx_journal_sessions_status ON journal_sessions(status);
CREATE INDEX idx_journal_sessions_created_at ON journal_sessions(created_at DESC);
CREATE INDEX idx_journal_sessions_user_active ON journal_sessions(user_id, status) WHERE status = 'active';

-- ═══════════════════════════════════════════════════════════════════════════════
-- ENTRIES
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE journal_entries (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    session_id BIGINT NOT NULL REFERENCES journal_sessions(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Entry type
    entry_type VARCHAR(30) NOT NULL,

    -- Content
    content TEXT NOT NULL,
    content_compact TEXT,

    -- Vector embedding (1536 dimensions for text-embedding-3-small)
    embedding vector(1536),

    -- Linking
    parent_entry_id BIGINT REFERENCES journal_entries(id),
    references_entry_ids BIGINT[],

    -- For assumptions
    assumption_status VARCHAR(20),

    -- Metadata
    importance_score DECIMAL(3,2) DEFAULT 0.50,
    was_challenged BOOLEAN DEFAULT FALSE,
    was_revised BOOLEAN DEFAULT FALSE,
    confidence_before DECIMAL(3,2),
    confidence_after DECIMAL(3,2),

    -- For AI responses
    model_id VARCHAR(100),
    prompt_tokens INTEGER,
    completion_tokens INTEGER,

    -- For challenges
    challenge_type VARCHAR(30),
    challenge_answered BOOLEAN,

    -- Evidence (for assumptions)
    supporting_evidence TEXT[],
    contradicting_evidence TEXT[],

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_entries_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_entries_type_check CHECK (entry_type IN (
        'baseline', 'hypothesis', 'assumption', 'ai_prompt',
        'ai_response', 'challenge', 'reflection', 'revision', 'synthesis'
    )),
    CONSTRAINT journal_entries_assumption_status_check CHECK (
        assumption_status IS NULL OR assumption_status IN ('unverified', 'supported', 'contradicted', 'questioned')
    ),
    CONSTRAINT journal_entries_challenge_type_check CHECK (
        challenge_type IS NULL OR challenge_type IN ('devils_advocate', 'blind_spot_explorer', 'feynman_tutor', 'logic_auditor')
    )
);

CREATE INDEX idx_journal_entries_session_id ON journal_entries(session_id);
CREATE INDEX idx_journal_entries_user_id ON journal_entries(user_id);
CREATE INDEX idx_journal_entries_type ON journal_entries(entry_type);
CREATE INDEX idx_journal_entries_created_at ON journal_entries(created_at);
CREATE INDEX idx_journal_entries_session_type ON journal_entries(session_id, entry_type);

-- HNSW index for vector similarity search
-- Using cosine distance for text embeddings
CREATE INDEX idx_journal_entries_embedding ON journal_entries
    USING hnsw (embedding vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);

-- Partial index for assumptions only
CREATE INDEX idx_journal_entries_assumptions ON journal_entries(session_id, assumption_status)
    WHERE entry_type = 'assumption';

-- ═══════════════════════════════════════════════════════════════════════════════
-- COGNITIVE METRICS (time-series)
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE journal_metrics (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Time bucket
    period_date DATE NOT NULL,

    -- Autonomy metrics
    sessions_with_baseline INTEGER DEFAULT 0,
    total_sessions INTEGER DEFAULT 0,
    autonomy_score DECIMAL(5,4),

    -- Reflection metrics
    reflection_entries INTEGER DEFAULT 0,
    avg_reflection_depth DECIMAL(5,2),

    -- Challenge metrics
    challenges_issued INTEGER DEFAULT 0,
    challenges_engaged INTEGER DEFAULT 0,

    -- Acceptance metrics
    ai_responses_total INTEGER DEFAULT 0,
    ai_responses_modified INTEGER DEFAULT 0,
    ai_responses_accepted INTEGER DEFAULT 0,
    creative_divergence DECIMAL(5,4),

    -- Assumption metrics
    assumptions_created INTEGER DEFAULT 0,
    assumptions_tested INTEGER DEFAULT 0,
    assumptions_overturned INTEGER DEFAULT 0,

    -- Computed CSI
    csi_score DECIMAL(5,2),

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_metrics_user_date_unique UNIQUE (user_id, period_date)
);

CREATE INDEX idx_journal_metrics_user_period ON journal_metrics(user_id, period_date DESC);

-- ═══════════════════════════════════════════════════════════════════════════════
-- TOPICS (knowledge synthesis)
-- ═══════════════════════════════════════════════════════════════════════════════

CREATE TABLE journal_topics (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES journal_users(id) ON DELETE CASCADE,

    -- Topic
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Vector for topic clustering
    embedding vector(1536),

    -- Evolution tracking
    belief_snapshots JSONB DEFAULT '[]'::jsonb,

    -- Linkage
    related_session_ids BIGINT[],

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_topics_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_topics_user_name_unique UNIQUE (user_id, name)
);

CREATE INDEX idx_journal_topics_user_id ON journal_topics(user_id);
CREATE INDEX idx_journal_topics_embedding ON journal_topics
    USING hnsw (embedding vector_cosine_ops);

-- ═══════════════════════════════════════════════════════════════════════════════
-- FUNCTIONS
-- ═══════════════════════════════════════════════════════════════════════════════

-- Function to update session metrics on entry insert
CREATE OR REPLACE FUNCTION update_session_metrics()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE journal_sessions
    SET
        updated_at = now(),
        baseline_captured = CASE
            WHEN NEW.entry_type = 'baseline' THEN TRUE
            ELSE baseline_captured
        END,
        challenge_count = CASE
            WHEN NEW.entry_type = 'challenge' THEN challenge_count + 1
            ELSE challenge_count
        END,
        reflection_count = CASE
            WHEN NEW.entry_type = 'reflection' THEN reflection_count + 1
            ELSE reflection_count
        END,
        ai_response_count = CASE
            WHEN NEW.entry_type = 'ai_response' THEN ai_response_count + 1
            ELSE ai_response_count
        END
    WHERE id = NEW.session_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_session_metrics
AFTER INSERT ON journal_entries
FOR EACH ROW
EXECUTE FUNCTION update_session_metrics();

-- Function to update user stats
CREATE OR REPLACE FUNCTION update_user_stats()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE journal_users
    SET
        updated_at = now(),
        total_entries = total_entries + 1
    WHERE id = NEW.user_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_user_stats
AFTER INSERT ON journal_entries
FOR EACH ROW
EXECUTE FUNCTION update_user_stats();

-- ═══════════════════════════════════════════════════════════════════════════════
-- VIEWS
-- ═══════════════════════════════════════════════════════════════════════════════

-- View for session summaries
CREATE VIEW journal_session_summaries AS
SELECT
    s.id,
    s.public_id,
    s.user_id,
    s.title,
    s.purpose,
    s.session_type,
    s.status,
    s.baseline_captured,
    s.challenge_count,
    s.reflection_count,
    s.ai_response_count,
    s.created_at,
    s.updated_at,
    s.closed_at,
    COUNT(e.id) AS entry_count,
    COUNT(e.id) FILTER (WHERE e.entry_type = 'assumption') AS assumption_count,
    COUNT(e.id) FILTER (WHERE e.entry_type = 'assumption' AND e.assumption_status = 'unverified') AS unverified_count,
    COUNT(e.id) FILTER (WHERE e.entry_type = 'assumption' AND e.assumption_status = 'supported') AS supported_count,
    COUNT(e.id) FILTER (WHERE e.entry_type = 'assumption' AND e.assumption_status = 'contradicted') AS contradicted_count
FROM journal_sessions s
LEFT JOIN journal_entries e ON e.session_id = s.id
GROUP BY s.id;

-- View for user CSI history
CREATE VIEW journal_user_csi_history AS
SELECT
    user_id,
    period_date,
    csi_score,
    autonomy_score,
    creative_divergence,
    LAG(csi_score) OVER (PARTITION BY user_id ORDER BY period_date) AS prev_csi_score,
    csi_score - LAG(csi_score) OVER (PARTITION BY user_id ORDER BY period_date) AS csi_delta
FROM journal_metrics
ORDER BY user_id, period_date DESC;
