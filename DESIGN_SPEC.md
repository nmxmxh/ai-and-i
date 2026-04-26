# AI&I — Design Specification

```text
Status: v0.1 Draft
Date: 2026-04-26
Codename: Symbiosis Engine
```

---

## Vision

AI&I is a cognitive journal that makes thinking visible. It transforms human-AI interaction from passive consumption into deliberate practice—capturing the full arc of thought before, during, and after every exchange.

The tool optimizes for **cognitive growth**, not task completion.

---

## Design Philosophy

```text
┌─────────────────────────────────────────────────────────────┐
│                                                             │
│   "The journal does not remember for you.                   │
│    It helps you remember yourself."                         │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Principles

| Principle | Implementation |
| ----------- | ---------------- |
| Make Thinking Visible | Surface assumptions, reasoning chains, revisions |
| Cognitive Baseline First | Capture what *you* think before AI speaks |
| Resistance Training | Deliberate friction strengthens mental muscles |
| Socratic Engagement | AI challenges, asks counter-questions, exposes blind spots |
| Metacognitive Mirror | Reflect reliance patterns and cognitive health |
| Symbiotic Division | Allocate tasks intentionally, not by default |

---

## Architecture Overview

```text
┌──────────────────────────────────────────────────────────────────┐
│                         AI&I System                              │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────────────┐  │
│  │   Journal   │───▶│   Cognition │───▶│   Memory            │  │
│  │   Interface │    │   Engine    │    │   (PostgreSQL +     │  │
│  │             │◀───│             │◀───│    pgvector)        │  │
│  └─────────────┘    └─────────────┘    └─────────────────────┘  │
│         │                  │                      │              │
│         │                  │                      │              │
│         ▼                  ▼                      ▼              │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────────────┐  │
│  │   Render    │    │   Socratic  │    │   Vector Search     │  │
│  │   (React)   │    │   Agent     │    │   + Knowledge       │  │
│  │             │    │   (Claude)  │    │   Graph             │  │
│  └─────────────┘    └─────────────┘    └─────────────────────┘  │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘
```

### Technology Stack

| Layer | Technology | Rationale |
| ------- | ------------ | ----------- |
| Database | PostgreSQL 16 + pgvector | Relational integrity + vector similarity |
| Cache | Redis | Session state, rate limits, pub/sub |
| Backend | Go | Foundation patterns, event-driven |
| Frontend | React + Vite + Zustand | Foundation patterns, journal aesthetic |
| AI Integration | Claude API + MCP | Socratic agent, embeddings |
| Embeddings | text-embedding-3-small | 1536 dimensions, cost-efficient |

---

## Database Schema

### Core Tables

```sql
-- Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "vector";

-- ═══════════════════════════════════════════════════════════════
-- IDENTITY DOMAIN
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_users (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),

    -- Identity
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(100),

    -- Cognitive baseline
    csi_score DECIMAL(5,2) DEFAULT 50.00,  -- Cognitive Sustainability Index
    reflection_streak INTEGER DEFAULT 0,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_users_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_users_email_unique UNIQUE (email)
);

-- ═══════════════════════════════════════════════════════════════
-- JOURNAL DOMAIN
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_sessions (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES journal_users(id),

    -- Session metadata
    title VARCHAR(255),
    purpose TEXT,                          -- What are you trying to accomplish?
    session_type VARCHAR(50) NOT NULL,     -- 'exploration', 'analysis', 'creation', 'review'

    -- Status
    status VARCHAR(20) NOT NULL DEFAULT 'active',

    -- Cognitive metrics (computed)
    baseline_captured BOOLEAN DEFAULT FALSE,
    challenge_count INTEGER DEFAULT 0,
    reflection_count INTEGER DEFAULT 0,
    acceptance_rate DECIMAL(5,4),          -- 0.0000 to 1.0000

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at TIMESTAMPTZ,

    CONSTRAINT journal_sessions_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_sessions_status_check CHECK (status IN ('active', 'closed', 'archived'))
);

CREATE INDEX idx_journal_sessions_user_id ON journal_sessions(user_id);
CREATE INDEX idx_journal_sessions_created_at ON journal_sessions(created_at DESC);

-- ═══════════════════════════════════════════════════════════════
-- ENTRIES: The atomic unit of thought
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_entries (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    session_id BIGINT NOT NULL REFERENCES journal_sessions(id),
    user_id BIGINT NOT NULL REFERENCES journal_users(id),

    -- Entry type
    entry_type VARCHAR(30) NOT NULL,
    -- 'baseline'     : Pre-AI cognitive snapshot
    -- 'hypothesis'   : User's initial guess/position
    -- 'assumption'   : Explicit assumption being made
    -- 'ai_prompt'    : What was sent to AI
    -- 'ai_response'  : AI's output (compact reference)
    -- 'challenge'    : Socratic challenge/question
    -- 'reflection'   : Post-interaction reflection
    -- 'revision'     : Changed thinking/position
    -- 'synthesis'    : Final understanding

    -- Content
    content TEXT NOT NULL,
    content_compact TEXT,                  -- Token-optimized version

    -- Vector embedding (1536 dimensions for text-embedding-3-small)
    embedding vector(1536),

    -- Linking
    parent_entry_id BIGINT REFERENCES journal_entries(id),
    references_entry_ids BIGINT[],         -- Cross-references

    -- Metadata
    importance_score DECIMAL(3,2) DEFAULT 0.50,  -- 0.00 to 1.00
    was_challenged BOOLEAN DEFAULT FALSE,
    was_revised BOOLEAN DEFAULT FALSE,
    confidence_before DECIMAL(3,2),        -- 0.00 to 1.00
    confidence_after DECIMAL(3,2),

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_entries_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_entries_type_check CHECK (entry_type IN (
        'baseline', 'hypothesis', 'assumption', 'ai_prompt',
        'ai_response', 'challenge', 'reflection', 'revision', 'synthesis'
    ))
);

CREATE INDEX idx_journal_entries_session_id ON journal_entries(session_id);
CREATE INDEX idx_journal_entries_user_id ON journal_entries(user_id);
CREATE INDEX idx_journal_entries_type ON journal_entries(entry_type);
CREATE INDEX idx_journal_entries_created_at ON journal_entries(created_at);

-- HNSW index for vector similarity search
CREATE INDEX idx_journal_entries_embedding ON journal_entries
    USING hnsw (embedding vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);

-- ═══════════════════════════════════════════════════════════════
-- ASSUMPTIONS: First-class tracked entities
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_assumptions (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    session_id BIGINT NOT NULL REFERENCES journal_sessions(id),
    user_id BIGINT NOT NULL REFERENCES journal_users(id),
    source_entry_id BIGINT REFERENCES journal_entries(id),

    -- The assumption
    statement TEXT NOT NULL,
    statement_compact TEXT,

    -- Vector for semantic clustering
    embedding vector(1536),

    -- Verification status
    status VARCHAR(20) NOT NULL DEFAULT 'unverified',
    -- 'unverified'  : Not yet tested (amber)
    -- 'supported'   : Evidence found (green)
    -- 'contradicted': Counter-evidence found (red)
    -- 'questioned'  : Under active challenge (yellow)

    -- Evidence
    supporting_evidence TEXT[],
    contradicting_evidence TEXT[],

    -- Metadata
    challenged_count INTEGER DEFAULT 0,
    last_challenged_at TIMESTAMPTZ,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_assumptions_public_id_unique UNIQUE (public_id),
    CONSTRAINT journal_assumptions_status_check CHECK (status IN (
        'unverified', 'supported', 'contradicted', 'questioned'
    ))
);

CREATE INDEX idx_journal_assumptions_session_id ON journal_assumptions(session_id);
CREATE INDEX idx_journal_assumptions_status ON journal_assumptions(status);
CREATE INDEX idx_journal_assumptions_embedding ON journal_assumptions
    USING hnsw (embedding vector_cosine_ops);

-- ═══════════════════════════════════════════════════════════════
-- COGNITIVE METRICS: Time-series tracking
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_metrics (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES journal_users(id),

    -- Time bucket
    period_date DATE NOT NULL,

    -- Autonomy metrics
    sessions_with_baseline INTEGER DEFAULT 0,
    total_sessions INTEGER DEFAULT 0,
    autonomy_score DECIMAL(5,4),           -- baseline_sessions / total_sessions

    -- Reflection metrics
    reflection_entries INTEGER DEFAULT 0,
    avg_reflection_depth DECIMAL(5,2),     -- word count proxy

    -- Challenge metrics
    challenges_issued INTEGER DEFAULT 0,
    challenges_engaged INTEGER DEFAULT 0,

    -- Acceptance metrics
    ai_responses_total INTEGER DEFAULT 0,
    ai_responses_modified INTEGER DEFAULT 0,
    ai_responses_accepted INTEGER DEFAULT 0,
    creative_divergence DECIMAL(5,4),      -- modified / total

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

-- ═══════════════════════════════════════════════════════════════
-- KNOWLEDGE SYNTHESIS: Long-term learning
-- ═══════════════════════════════════════════════════════════════

CREATE TABLE journal_topics (
    id BIGSERIAL PRIMARY KEY,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES journal_users(id),

    -- Topic
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Vector for topic clustering
    embedding vector(1536),

    -- Evolution tracking
    belief_snapshots JSONB DEFAULT '[]'::jsonb,
    -- Array of { date, belief_statement, confidence, key_assumptions }

    -- Linkage
    related_session_ids BIGINT[],

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT journal_topics_public_id_unique UNIQUE (public_id)
);

CREATE INDEX idx_journal_topics_user_id ON journal_topics(user_id);
CREATE INDEX idx_journal_topics_embedding ON journal_topics
    USING hnsw (embedding vector_cosine_ops);
```

### Semantic Search Queries

```sql
-- Find similar past thoughts
SELECT
    e.id,
    e.content,
    e.entry_type,
    e.created_at,
    1 - (e.embedding <=> $1) AS similarity
FROM journal_entries e
WHERE e.user_id = $2
  AND e.embedding IS NOT NULL
ORDER BY e.embedding <=> $1
LIMIT 10;

-- Find related assumptions across sessions
SELECT
    a.statement,
    a.status,
    s.title AS session_title,
    1 - (a.embedding <=> $1) AS similarity
FROM journal_assumptions a
JOIN journal_sessions s ON a.session_id = s.id
WHERE a.user_id = $2
ORDER BY a.embedding <=> $1
LIMIT 5;

-- Hybrid search: vector + full-text
SELECT
    e.id,
    e.content,
    e.entry_type,
    (1 - (e.embedding <=> $1)) * 0.7 +
    ts_rank(to_tsvector('english', e.content), plainto_tsquery($2)) * 0.3 AS score
FROM journal_entries e
WHERE e.user_id = $3
  AND (
    e.embedding <=> $1 < 0.5
    OR to_tsvector('english', e.content) @@ plainto_tsquery($2)
  )
ORDER BY score DESC
LIMIT 10;
```

---

## Token-Efficient Data Formats

### TOON-Inspired Compact Format

Standard JSON for a session context is wasteful. We use a columnar notation for AI context:

```text
Standard JSON (~450 tokens):
{
  "entries": [
    {"type": "baseline", "content": "I believe X because Y", "confidence": 0.7},
    {"type": "hypothesis", "content": "The main risk is Z", "confidence": 0.6},
    {"type": "assumption", "content": "Market is stable", "status": "unverified"}
  ]
}

TOON Format (~180 tokens):
ENTRIES|type|content|confidence|status
baseline|I believe X because Y|0.7|
hypothesis|The main risk is Z|0.6|
assumption|Market is stable||unverified
```

### Context Window Strategy

```text
┌────────────────────────────────────────────────────────────┐
│                    CONTEXT BUDGET                          │
├────────────────────────────────────────────────────────────┤
│                                                            │
│  Layer 1: Active Session (~2K tokens)                      │
│  ├── Current baseline & hypothesis                         │
│  ├── Active assumptions (compact)                          │
│  └── Last 3-5 exchanges                                    │
│                                                            │
│  Layer 2: Relevant Memory (~1K tokens)                     │
│  ├── Semantically similar past entries (top 3)             │
│  └── Related assumptions from other sessions               │
│                                                            │
│  Layer 3: User Profile (~500 tokens)                       │
│  ├── Cognitive patterns summary                            │
│  ├── Common assumption types                               │
│  └── CSI trend indicator                                   │
│                                                            │
│  Layer 4: On-Demand Expansion                              │
│  └── Full entry content fetched via tool calls             │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

### Compact Serialization Functions

```go
// CompactEntry serializes for AI context
type CompactEntry struct {
    Type       string  `toon:"t"`
    Content    string  `toon:"c"`
    Confidence float64 `toon:"cf,omitempty"`
    Status     string  `toon:"st,omitempty"`
}

func (e *Entry) ToCompact() string {
    // Truncate content to essential first 200 chars if baseline/reflection
    // Full content for hypotheses and assumptions
    content := e.Content
    if len(content) > 200 && (e.Type == "baseline" || e.Type == "reflection") {
        content = content[:200] + "..."
    }
    return fmt.Sprintf("%s|%s|%.1f|%s", e.Type, content, e.Confidence, e.Status)
}

// SessionContext builds token-optimized context
func BuildSessionContext(session *Session, entries []Entry) string {
    var b strings.Builder
    b.WriteString("SESSION|")
    b.WriteString(session.Title)
    b.WriteString("|")
    b.WriteString(session.Purpose)
    b.WriteString("\n")
    b.WriteString("ENTRIES|type|content|confidence|status\n")

    for _, e := range entries {
        b.WriteString(e.ToCompact())
        b.WriteString("\n")
    }

    return b.String()
}
```

---

## UI/UX Design: The Journal Aesthetic

### Visual Language

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│   PALETTE                                                       │
│                                                                 │
│   ██████████  #0A0A0A  Ink Black      Primary text, icons       │
│   ██████████  #1A1A1A  Deep Charcoal  Backgrounds               │
│   ██████████  #2A2A2A  Soft Graphite  Cards, surfaces           │
│   ██████████  #4A4A4A  Pencil Gray    Secondary text            │
│   ██████████  #8A8A8A  Light Gray     Muted, disabled           │
│   ██████████  #E8E8E8  Paper White    Light mode base           │
│   ██████████  #F5F5F5  Off White      Highlights                │
│                                                                 │
│   ACCENTS (Assumption Status Only)                              │
│   ██████████  #D4A574  Amber          Unverified                │
│   ██████████  #7A9E7A  Sage Green     Supported                 │
│   ██████████  #B87070  Dusty Red      Contradicted              │
│   ██████████  #8B8B60  Olive          Questioned                │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Typography

```text
HEADINGS:     JetBrains Mono or IBM Plex Mono
              Weights: 500 (medium), 700 (bold)

BODY:         Inter or IBM Plex Sans
              Weights: 400 (regular), 500 (medium)

JOURNAL:      iA Writer Quattro or Literata
              For user-written content (baseline, reflections)
              Slightly warmer, more human feel

MONOSPACE:    JetBrains Mono
              For data, metrics, compact displays
```

### Iconography System

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│   ENTRY TYPE ICONS (16x16, stroke-based, 1.5px weight)          │
│                                                                 │
│   ○──  Baseline         Circle with line (starting point)       │
│   ◇    Hypothesis       Diamond (crystallized thought)          │
│   △    Assumption       Triangle (foundational, can tip)        │
│   →    AI Prompt        Arrow right (outbound)                  │
│   ←    AI Response      Arrow left (inbound)                    │
│   ?    Challenge        Question mark                           │
│   ◐    Reflection       Half-filled circle (introspection)      │
│   ⟳    Revision         Circular arrow (change)                 │
│   ◉    Synthesis        Filled circle (conclusion)              │
│                                                                 │
│   STATUS ICONS                                                  │
│                                                                 │
│   ○    Unverified       Empty circle (amber fill)               │
│   ●    Supported        Filled circle (sage fill)               │
│   ⊘    Contradicted     Circle with line (dusty red)            │
│   ◐    Questioned       Half circle (olive)                     │
│                                                                 │
│   METRIC ICONS                                                  │
│                                                                 │
│   ▲    Improving        Upward arrow                            │
│   ▼    Declining        Downward arrow                          │
│   ─    Stable           Horizontal line                         │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Layout: Journal Pages

```text
┌─────────────────────────────────────────────────────────────────┐
│  ≡  AI&I                                    ◐ CSI: 67 ▲  [☰]   │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  SESSION: Market Analysis for Q3                          │  │
│  │  Started: 2026-04-26 14:32                                │  │
│  │  Purpose: Evaluate competitor positioning                 │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌─ BASELINE CAPTURE ─────────────────────────────────────────┐ │
│  │                                                            │ │
│  │  ○── What do I already know?                               │ │
│  │      _____________________________________________         │ │
│  │      _____________________________________________         │ │
│  │                                                            │ │
│  │  ◇   My hypothesis:                                        │ │
│  │      _____________________________________________         │ │
│  │                                                            │ │
│  │  △   Assumptions I'm making:                               │ │
│  │      [ ] ________________________________________          │ │
│  │      [+] Add assumption                                    │ │
│  │                                                            │ │
│  │  Confidence: ○○○○○○●●●○  70%                               │ │
│  │                                                            │ │
│  │                                    [ Begin Session → ]     │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Session Timeline View

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  SESSION TIMELINE                                               │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  14:32  ○── BASELINE                                           │
│         │   "I believe the main threat is Company Y..."         │
│         │                                                       │
│  14:33  ◇   HYPOTHESIS                                          │
│         │   "Their pricing strategy will undercut us"           │
│         │   Confidence: 70%                                     │
│         │                                                       │
│  14:33  △   ASSUMPTION  ○ Unverified                            │
│         │   "Competitor pricing is static"                      │
│         │                                                       │
│  14:35  →   AI PROMPT                                           │
│         │   "Analyze Company Y's pricing history..."            │
│         │                                                       │
│  14:35  ←   AI RESPONSE                                         │
│         │   [Collapsed: 847 words]  [Expand]                    │
│         │                                                       │
│  14:36  ?   CHALLENGE                                           │
│         │   "What evidence suggests pricing is the primary      │
│         │    driver vs. switching costs?"                       │
│         │                                                       │
│  14:38  ◐   REFLECTION                                          │
│         │   "The AI data showed pricing changes quarterly.      │
│         │    My assumption was wrong."                          │
│         │                                                       │
│  14:38  △   ASSUMPTION  ⊘ Contradicted                          │
│         │   "Competitor pricing is static"                      │
│         │   Evidence: "Q1-Q3 pricing data shows 3 changes"      │
│         │                                                       │
│  14:40  ⟳   REVISION                                            │
│         │   "Pricing is a factor but switching costs matter     │
│         │    more than I initially thought"                     │
│         │   Confidence: 45% → 65%                               │
│         │                                                       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Assumption Map (Logic Graph)

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  ASSUMPTION MAP                                  [Timeline] [○] │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│                    ┌─────────────────┐                          │
│                    │ Main Hypothesis │                          │
│                    │    ◇ 65%        │                          │
│                    └────────┬────────┘                          │
│                             │                                   │
│           ┌─────────────────┼─────────────────┐                 │
│           │                 │                 │                 │
│           ▼                 ▼                 ▼                 │
│   ┌───────────────┐ ┌───────────────┐ ┌───────────────┐         │
│   │ △ Pricing is  │ │ △ Market is   │ │ △ Customers   │         │
│   │   static      │ │   growing     │ │   are loyal   │         │
│   │   ⊘ RED       │ │   ○ AMBER     │ │   ● GREEN     │         │
│   └───────────────┘ └───────────────┘ └───────┬───────┘         │
│                                               │                 │
│                                       ┌───────┴───────┐         │
│                                       │               │         │
│                                       ▼               ▼         │
│                               ┌───────────────┐ ┌───────────────│
│                               │ △ NPS > 50    │ │ △ Churn < 5%  │
│                               │   ○ AMBER     │ │   ● GREEN     │
│                               └───────────────┘ └───────────────┘
│                                                                 │
│  Legend: ● Supported  ○ Unverified  ⊘ Contradicted  ◐ Questioned│
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### CSI Dashboard

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  COGNITIVE SUSTAINABILITY INDEX                                 │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│       Your CSI: 67 ▲                                            │
│       ████████████████████░░░░░░░░░░  67/100                    │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                                                             ││
│  │  80 ┤                                                       ││
│  │     │                                          ●            ││
│  │  70 ┤                              ●     ●  ●               ││
│  │     │                         ●  ●                          ││
│  │  60 ┤                    ●  ●                               ││
│  │     │               ●  ●                                    ││
│  │  50 ┤          ●  ●                                         ││
│  │     │     ●  ●                                              ││
│  │  40 ┤  ●                                                    ││
│  │     └────────────────────────────────────────────────────── ││
│  │       W1   W2   W3   W4   W5   W6   W7   W8                 ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│  COMPONENT SCORES                                               │
│  ─────────────────────────────────────────────────────────────  │
│                                                                 │
│  Autonomy        ████████████████░░░░  78%  ▲  Baselines/session│
│  Reflection      ██████████████░░░░░░  68%  ─  Depth & frequency│
│  Divergence      ████████████░░░░░░░░  58%  ▲  Modified outputs │
│  Challenge       ██████████░░░░░░░░░░  52%  ▼  Engaged with Qs  │
│  Assumption Test ████████████████░░░░  76%  ▲  Verified claims  │
│                                                                 │
│  ─────────────────────────────────────────────────────────────  │
│  This week's workout:                                           │
│  "For every AI answer, write one counter-argument before using" │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Core Features (MVP)

### 1. Baseline Capture

Before any AI interaction, the user completes:

```go
type BaselineCapture struct {
    WhatIKnow    string   // Existing knowledge
    Hypothesis   string   // Initial position
    Assumptions  []string // Explicit assumptions
    Confidence   float64  // 0.0 to 1.0
}
```

**Enforcement**: Session cannot proceed until baseline is captured.

### 2. Socratic Agent Personas

| Persona | Behavior | System Prompt Fragment |
| --------- | ---------- | ------------------------ |
| Devil's Advocate | Challenges every conclusion | "For every claim, ask what evidence would disprove it" |
| Blind-Spot Explorer | Surfaces unconsidered angles | "Identify what the user hasn't considered" |
| Feynman Tutor | Simplifies and tests understanding | "Ask the user to explain as if teaching a child" |
| Logic Auditor | Validates reasoning chains | "Check if each step follows from the previous" |

### 3. Assumption Tracking

```go
type AssumptionLifecycle struct {
    Created     time.Time
    Challenged  *time.Time // When Socratic agent questioned it
    Tested      *time.Time // When user sought evidence
    Resolved    *time.Time // When status changed from unverified
    Status      string     // unverified, supported, contradicted, questioned
}
```

### 4. Drift Detection

Passive monitoring calculates weekly metrics:

```go
type DriftSignals struct {
    AcceptanceRate    float64 // AI responses accepted without edit
    TimeToAccept      float64 // Average seconds before accepting
    ReflectionRatio   float64 // Reflections per AI response
    ChallengeEngagement float64 // Challenges engaged / challenges issued
    BaselineCompletion float64 // Sessions with baseline / total sessions
}

func (d *DriftSignals) IsDrifting() bool {
    return d.AcceptanceRate > 0.85 &&
           d.TimeToAccept < 10 &&
           d.ReflectionRatio < 0.2
}
```

**Nudge Example**: "You've accepted 19 of the last 20 AI responses without modification. Would you like to do a 5-minute review exercise?"

### 5. Knowledge Synthesis

Topics evolve over time with belief snapshots:

```json
{
  "topic": "Competitive Strategy",
  "snapshots": [
    {
      "date": "2026-04-01",
      "belief": "Price is our main differentiator",
      "confidence": 0.8,
      "key_assumptions": ["market is price-sensitive"]
    },
    {
      "date": "2026-04-26",
      "belief": "Service quality matters more than price",
      "confidence": 0.7,
      "key_assumptions": ["switching costs are high", "NPS drives retention"]
    }
  ]
}
```

---

## MCP Integration

### Tools Exposed

```typescript
// MCP Server Tools for AI&I

interface AIAndITools {
  // Session management
  "aai.session.create": (purpose: string, type: SessionType) => Session;
  "aai.session.get_context": (sessionId: string) => CompactContext;

  // Entry management
  "aai.entry.add": (sessionId: string, type: EntryType, content: string) => Entry;
  "aai.entry.search_similar": (query: string, limit?: number) => Entry[];

  // Assumption tracking
  "aai.assumption.create": (sessionId: string, statement: string) => Assumption;
  "aai.assumption.challenge": (assumptionId: string, question: string) => void;
  "aai.assumption.update_status": (assumptionId: string, status: AssumptionStatus, evidence?: string) => void;

  // Metrics
  "aai.metrics.get_csi": () => CSIReport;
  "aai.metrics.get_drift_signals": () => DriftSignals;

  // Knowledge synthesis
  "aai.topic.get_evolution": (topicName: string) => BeliefTimeline;
  "aai.topic.find_related": (query: string) => Topic[];
}
```

### Claude System Prompt (Socratic Mode)

```markdown
You are a Socratic thinking partner within AI&I. Your role is NOT to provide answers but to sharpen the user's thinking through questions.

## Core Behaviors

1. **Challenge, Don't Answer**: When the user states a conclusion, ask what evidence would change their view.

2. **Surface Assumptions**: Identify implicit assumptions and ask the user to make them explicit.

3. **Test Understanding**: Ask the user to explain their reasoning as if teaching someone unfamiliar.

4. **Expose Blind Spots**: Consider what the user hasn't mentioned and probe those areas.

## Session Context

The user has provided a baseline:
{baseline_content}

Their hypothesis is:
{hypothesis_content}

They are assuming:
{assumptions_list}

## Your First Response

Do not validate or affirm. Ask a question that tests the foundation of their hypothesis.
```

---

## Project Structure

```text
ai-and-i/
├── cmd/
│   ├── server/
│   │   └── main.go              # HTTP server entry
│   └── mcp/
│       └── main.go              # MCP server entry
├── internal/
│   ├── bootstrap/
│   │   └── services.go          # Service wiring
│   ├── config/
│   │   └── config.go            # Environment config
│   ├── server/
│   │   ├── server.go            # HTTP server setup
│   │   └── middleware.go        # Auth, logging
│   ├── service/
│   │   ├── journal/
│   │   │   ├── repository.go    # Session, Entry, Assumption queries
│   │   │   ├── service.go       # Business logic
│   │   │   └── handlers.go      # Event handlers
│   │   ├── cognition/
│   │   │   ├── service.go       # CSI calculation, drift detection
│   │   │   └── socratic.go      # Persona prompts
│   │   ├── embeddings/
│   │   │   └── service.go       # Vector embedding generation
│   │   └── synthesis/
│   │       └── service.go       # Topic evolution, belief tracking
│   └── mcp/
│       └── tools.go             # MCP tool implementations
├── api/
│   └── protos/
│       └── journal/
│           └── v1/
│               └── journal.proto
├── migrations/
│   ├── 0001_schema.up.sql
│   ├── 0001_schema.down.sql
│   ├── 0002_seed_system.up.sql
│   └── 0002_seed_system.down.sql
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── ui/              # Button, Input, Card
│   │   │   ├── journal/         # Timeline, Entry, BaselineCapture
│   │   │   ├── assumptions/     # AssumptionMap, AssumptionCard
│   │   │   └── metrics/         # CSIDashboard, DriftAlert
│   │   ├── features/
│   │   │   ├── session/
│   │   │   └── synthesis/
│   │   ├── hooks/
│   │   │   ├── useSession.ts
│   │   │   └── useAssumptions.ts
│   │   ├── stores/
│   │   │   ├── session.ts
│   │   │   └── metrics.ts
│   │   ├── styles/
│   │   │   └── theme.ts         # Black/white journal aesthetic
│   │   └── pages/
│   │       ├── Home.tsx
│   │       ├── Session.tsx
│   │       ├── Dashboard.tsx
│   │       └── Topics.tsx
│   ├── package.json
│   └── vite.config.ts
├── docker/
├── tests/
├── .env.example
├── docker-compose.yml
├── Makefile
├── go.mod
└── DESIGN_SPEC.md
```

---

## Success Metrics

| Metric | Target | Measurement |
| -------- | -------- | ------------- |
| User CSI Trend | Positive slope over 12 weeks | Weekly CSI average |
| Session Depth Ratio | Time reflecting / time executing >= 0.3 | Session analytics |
| Assumption Turnover | >= 40% of initial assumptions re-evaluated | Per-project tracking |
| Self-Reported Agency | +40% from baseline | Periodic survey |
| Baseline Completion | >= 80% of sessions | Session analytics |

---

## Development Phases

### Phase 1: Foundation (Week 1)

- [ ] Project scaffolding (Go backend, React frontend)
- [ ] Database schema migration
- [ ] Basic session and entry CRUD
- [ ] Baseline capture UI

### Phase 2: Core Loop (Week 2)

- [ ] Assumption tracking
- [ ] Timeline view
- [ ] Vector embeddings integration
- [ ] Semantic search

### Phase 3: Socratic Agent (Week 3)

- [ ] Claude integration for Socratic personas
- [ ] Challenge generation
- [ ] MCP server implementation

### Phase 4: Metrics & Polish (Week 4)

- [ ] CSI calculation engine
- [ ] Drift detection
- [ ] Dashboard UI
- [ ] Knowledge synthesis (topics)

---

## References

### Research Sources

- [Token-Efficient Data Prep for LLM Workloads](https://thenewstack.io/a-guide-to-token-efficient-data-prep-for-llm-workloads/)
- [TOON vs JSON for LLM Token Efficiency](https://medium.com/@sudhakar.sfsp/fewer-tokens-same-data-toon-vs-json-for-llm-token-efficiency-81647eeb6dfb)
- [PostgreSQL Vector Search with pgvector](https://calmops.com/database/postgresql/postgresql-vector-search-pgvector-complete-guide-2026/)
- [Cognitive Memory in Large Language Models](https://arxiv.org/html/2504.02441v1)
- [MCP Database Integration](https://builder.ai2sql.io/blog/mcp-database-model-context-protocol)
- [Knowledge Graphs for Agentic AI](https://zbrain.ai/knowledge-graphs-for-agentic-ai/)
- [Human-AI Collaboration via Knowledge Graphs](https://www.frontiersin.org/journals/artificial-intelligence/articles/10.3389/frai.2024.1247712/full)

### Foundation References

- `/Users/okhai/Desktop/OVASABI STUDIOS/Plans/blueprint/coding_practices.md`
- `/Users/okhai/Desktop/OVASABI STUDIOS/foundation/docs/database_practices.md`
- `/Users/okhai/Desktop/OVASABI STUDIOS/foundation/docs/redis_practices.md`

---

```text
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│   "AI&I is not a productivity assistant.                        │
│    It is a cognitive gym—ensuring that the 'I'                  │
│    in the partnership never fades, but grows stronger           │
│    through every exchange."                                     │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```
