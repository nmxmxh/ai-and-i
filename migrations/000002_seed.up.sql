-- AI&I Seed Data
-- Demo user and initial data for development/testing

-- ═══════════════════════════════════════════════════════════════════════════════
-- SUPER USER (Admin)
-- Email: super.user@ovasabi.studio
-- Password: password123 (bcrypt hashed)
-- ═══════════════════════════════════════════════════════════════════════════════

INSERT INTO journal_users (
    public_id,
    email,
    display_name,
    password_hash,
    csi_score,
    reflection_streak,
    total_sessions,
    total_entries,
    role_id,
    status,
    email_verified_at,
    created_at,
    updated_at
) VALUES (
    'a0000000-0000-0000-0000-000000000001'::uuid,
    'super.user@ovasabi.studio',
    'Super User',
    -- bcrypt hash of 'password123' (cost 12)
    '$2a$12$V3bpa2uRQymXnqRBjWynLOIMkQrURPJ.FZHrtWhGGAI2NI5peKvjq',
    75.00,
    7,
    12,
    48,
    1,  -- admin role
    'active',
    now(),
    now(),
    now()
) ON CONFLICT (email) DO NOTHING;

-- ═══════════════════════════════════════════════════════════════════════════════
-- DEMO SESSIONS
-- Pre-populated sessions showing various use cases
-- ═══════════════════════════════════════════════════════════════════════════════

-- Session 1: Completed exploration session
INSERT INTO journal_sessions (
    public_id,
    user_id,
    title,
    purpose,
    session_type,
    status,
    baseline_captured,
    challenge_count,
    reflection_count,
    ai_response_count,
    created_at,
    updated_at,
    closed_at
)
SELECT
    'b0000000-0000-0000-0000-000000000001'::uuid,
    id,
    'Understanding Cognitive Biases',
    'Explore how confirmation bias affects my decision-making process',
    'exploration',
    'closed',
    TRUE,
    3,
    2,
    4,
    now() - interval '7 days',
    now() - interval '6 days',
    now() - interval '6 days'
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Session 2: Active learning session
INSERT INTO journal_sessions (
    public_id,
    user_id,
    title,
    purpose,
    session_type,
    status,
    baseline_captured,
    challenge_count,
    reflection_count,
    ai_response_count,
    created_at,
    updated_at
)
SELECT
    'b0000000-0000-0000-0000-000000000002'::uuid,
    id,
    'Learning Rust Memory Model',
    'Build mental model of ownership and borrowing',
    'learning',
    'active',
    TRUE,
    1,
    1,
    2,
    now() - interval '1 day',
    now() - interval '2 hours'
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Session 3: Fresh creation session
INSERT INTO journal_sessions (
    public_id,
    user_id,
    title,
    purpose,
    session_type,
    status,
    baseline_captured,
    created_at,
    updated_at
)
SELECT
    'b0000000-0000-0000-0000-000000000003'::uuid,
    id,
    'API Design Decisions',
    'Design REST vs GraphQL tradeoffs for new project',
    'creation',
    'active',
    FALSE,
    now() - interval '30 minutes',
    now() - interval '30 minutes'
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- ═══════════════════════════════════════════════════════════════════════════════
-- DEMO ENTRIES
-- Sample entries demonstrating the journal workflow
-- ═══════════════════════════════════════════════════════════════════════════════

-- Session 1 Entries (Cognitive Biases)
-- Entry 1: Baseline
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    importance_score,
    confidence_before,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000001'::uuid,
    s.id,
    u.id,
    'baseline',
    'I believe I''m generally good at evaluating information objectively. I try to consider multiple perspectives before making decisions. However, I''ve noticed I sometimes seek out news sources that align with my existing views.',
    'BASELINE|believe objective evaluator|sometimes seek aligned sources|confidence 0.7',
    0.85,
    0.70,
    now() - interval '7 days'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000001'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Entry 2: Assumption
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    assumption_status,
    importance_score,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000002'::uuid,
    s.id,
    u.id,
    'assumption',
    'My decisions are mostly rational and based on evidence rather than emotion.',
    'ASMP|U|decisions rational evidence-based',
    'unverified',
    0.80,
    now() - interval '7 days' + interval '5 minutes'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000001'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Entry 3: AI Response with challenge
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    model_id,
    prompt_tokens,
    completion_tokens,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000003'::uuid,
    s.id,
    u.id,
    'ai_response',
    'Research suggests that even people who consider themselves objective thinkers are susceptible to confirmation bias. A study by Lord, Ross, and Lepper (1979) showed that people with opposing views on capital punishment both became more entrenched in their positions after reading the same mixed evidence. What recent decision have you made where you might have unconsciously favored information supporting your initial preference?',
    'AI|confirmation bias universal|Lord Ross Lepper 1979|question recent decision',
    'claude-sonnet-4-20250514',
    245,
    187,
    now() - interval '7 days' + interval '10 minutes'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000001'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Entry 4: Challenge
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    challenge_type,
    challenge_answered,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000004'::uuid,
    s.id,
    u.id,
    'challenge',
    'You mentioned seeking news sources that align with your views. Consider: if you were truly objective, wouldn''t you actively seek out sources that challenge your perspective? What would it look like to deliberately expose yourself to opposing viewpoints for one week?',
    'CHALLENGE|devils_advocate|seek opposing sources experiment',
    'devils_advocate',
    TRUE,
    now() - interval '6 days' + interval '30 minutes'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000001'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Entry 5: Reflection
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    importance_score,
    confidence_before,
    confidence_after,
    was_challenged,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000005'::uuid,
    s.id,
    u.id,
    'reflection',
    'The AI''s challenge made me realize that my news consumption is more curated than I thought. I''m going to try the one-week experiment of deliberately reading sources I usually avoid. I now suspect my assumption about being evidence-based is less true than I believed.',
    'REFLECTION|news more curated than thought|will try experiment|assumption questioned',
    0.90,
    0.70,
    0.45,
    TRUE,
    now() - interval '6 days' + interval '1 hour'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000001'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Update assumption status based on reflection
UPDATE journal_entries
SET assumption_status = 'questioned'
WHERE public_id = 'c0000000-0000-0000-0000-000000000002'::uuid;

-- Session 2 Entries (Rust Memory Model)
-- Entry 1: Baseline
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    importance_score,
    confidence_before,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000010'::uuid,
    s.id,
    u.id,
    'baseline',
    'I understand basic memory management from C/C++: stack vs heap, pointers, manual allocation. I''ve heard Rust uses "ownership" but I''m not clear how it differs from RAII or smart pointers. My goal is to understand why Rust''s approach prevents entire classes of bugs.',
    'BASELINE|know C memory mgmt|unclear on ownership vs RAII|goal understand bug prevention',
    0.85,
    0.40,
    now() - interval '1 day'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000002'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- Entry 2: Hypothesis
INSERT INTO journal_entries (
    public_id,
    session_id,
    user_id,
    entry_type,
    content,
    content_compact,
    importance_score,
    created_at
)
SELECT
    'c0000000-0000-0000-0000-000000000011'::uuid,
    s.id,
    u.id,
    'hypothesis',
    'Rust''s ownership is probably just compile-time enforced smart pointers. The borrowing rules likely map to const vs non-const references in C++.',
    'HYPO|ownership = compile-time smart pointers|borrowing = const refs',
    0.75,
    now() - interval '1 day' + interval '10 minutes'
FROM journal_users u
JOIN journal_sessions s ON s.user_id = u.id AND s.public_id = 'b0000000-0000-0000-0000-000000000002'::uuid
WHERE u.email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

-- ═══════════════════════════════════════════════════════════════════════════════
-- DEMO METRICS
-- Sample metrics showing CSI progression
-- ═══════════════════════════════════════════════════════════════════════════════

INSERT INTO journal_metrics (
    user_id,
    period_date,
    sessions_with_baseline,
    total_sessions,
    autonomy_score,
    reflection_entries,
    avg_reflection_depth,
    challenges_issued,
    challenges_engaged,
    ai_responses_total,
    ai_responses_modified,
    ai_responses_accepted,
    creative_divergence,
    assumptions_created,
    assumptions_tested,
    assumptions_overturned,
    csi_score
)
SELECT
    id,
    (now() - interval '7 days')::date,
    1, 1,
    0.75,
    2, 3.5,
    3, 2,
    4, 1, 3,
    0.25,
    3, 2, 1,
    68.50
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT (user_id, period_date) DO NOTHING;

INSERT INTO journal_metrics (
    user_id,
    period_date,
    sessions_with_baseline,
    total_sessions,
    autonomy_score,
    reflection_entries,
    avg_reflection_depth,
    challenges_issued,
    challenges_engaged,
    ai_responses_total,
    ai_responses_modified,
    ai_responses_accepted,
    creative_divergence,
    assumptions_created,
    assumptions_tested,
    assumptions_overturned,
    csi_score
)
SELECT
    id,
    (now() - interval '1 day')::date,
    2, 2,
    0.85,
    1, 4.0,
    1, 1,
    2, 0, 2,
    0.30,
    1, 0, 0,
    72.25
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT (user_id, period_date) DO NOTHING;

-- ═══════════════════════════════════════════════════════════════════════════════
-- DEMO TOPICS
-- Knowledge synthesis topics
-- ═══════════════════════════════════════════════════════════════════════════════

INSERT INTO journal_topics (
    public_id,
    user_id,
    name,
    description,
    belief_snapshots,
    created_at,
    updated_at
)
SELECT
    'd0000000-0000-0000-0000-000000000001'::uuid,
    id,
    'Cognitive Biases',
    'Understanding and mitigating systematic errors in thinking',
    '[{"date": "2026-04-19", "belief": "I am mostly objective", "confidence": 0.7}, {"date": "2026-04-20", "belief": "I am susceptible to confirmation bias like everyone", "confidence": 0.85}]'::jsonb,
    now() - interval '7 days',
    now() - interval '6 days'
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;

INSERT INTO journal_topics (
    public_id,
    user_id,
    name,
    description,
    created_at,
    updated_at
)
SELECT
    'd0000000-0000-0000-0000-000000000002'::uuid,
    id,
    'Rust Programming',
    'Systems programming with memory safety guarantees',
    now() - interval '1 day',
    now() - interval '2 hours'
FROM journal_users WHERE email = 'super.user@ovasabi.studio'
ON CONFLICT DO NOTHING;
