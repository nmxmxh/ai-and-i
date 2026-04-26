@0xc0911c1a1a5ea001;

# Cognitive Arena Protocol
# Zero-copy memory structures for AI-human collaboration journaling
#
# Design Philosophy:
# 1. Store in binary (Cap'n Proto) - fast, compact, zero-copy
# 2. Generate AI context (CWF) on-demand or pre-cache
# 3. Embeddings stored in contiguous pages for locality
# 4. Dual representation with automatic bridging

const ARENA_SCHEMA_VERSION :UInt32 = 1;
const ARENA_MAGIC :UInt32 = 0x41414E49;  # "AANI" - AI And I

# ═══════════════════════════════════════════════════════════════════════════════
# COGNITIVE ARENA LAYOUT
# ═══════════════════════════════════════════════════════════════════════════════
#
# The Cognitive Arena is a SharedArrayBuffer-based memory region that holds
# an entire thinking session with zero serialization overhead.
#
# Layout:
# ┌──────────────────────────────────────────────────────────────────────────┐
# │ Header (256 bytes)           - Magic, version, counters                  │
# ├──────────────────────────────────────────────────────────────────────────┤
# │ Epochs (256 bytes)           - Atomic synchronization slots              │
# ├──────────────────────────────────────────────────────────────────────────┤
# │ Entry Index (16KB)           - Fixed-size entry descriptors              │
# ├──────────────────────────────────────────────────────────────────────────┤
# │ Context Cache (64KB)         - Pre-computed CWF text for AI              │
# ├──────────────────────────────────────────────────────────────────────────┤
# │ Embedding Pages (variable)   - Contiguous float32 vectors                │
# ├──────────────────────────────────────────────────────────────────────────┤
# │ Content Pages (variable)     - Entry content and metadata                │
# └──────────────────────────────────────────────────────────────────────────┘

const ARENA_OFFSET_HEADER :UInt32 = 0;
const ARENA_HEADER_BYTES :UInt32 = 256;

const ARENA_OFFSET_EPOCHS :UInt32 = 256;
const ARENA_EPOCH_BYTES :UInt32 = 256;
const ARENA_EPOCH_COUNT :UInt32 = 32;

# Epoch slot indices
const IDX_CONTEXT_VERSION :UInt32 = 0;      # Increments when context cache invalidated
const IDX_ENTRY_COUNT :UInt32 = 1;          # Total entries in session
const IDX_ASSUMPTION_COUNT :UInt32 = 2;     # Active assumptions
const IDX_EMBEDDING_PAGE_HEAD :UInt32 = 3;  # Next embedding page offset
const IDX_CONTENT_PAGE_HEAD :UInt32 = 4;    # Next content page offset
const IDX_CWF_LENGTH :UInt32 = 5;           # Current CWF cache length
const IDX_DIRTY_FLAG :UInt32 = 6;           # 1 = context cache needs rebuild

# Entry index: fixed-size descriptors for fast random access
const ARENA_OFFSET_ENTRY_INDEX :UInt32 = 512;
const ARENA_ENTRY_DESCRIPTOR_SIZE :UInt32 = 64;
const ARENA_MAX_ENTRIES :UInt32 = 256;
const ARENA_ENTRY_INDEX_BYTES :UInt32 = 16384;  # 256 * 64

# Context cache: pre-computed CWF text for AI consumption
const ARENA_OFFSET_CONTEXT_CACHE :UInt32 = 16896;
const ARENA_CONTEXT_CACHE_BYTES :UInt32 = 65536;  # 64KB for ~15K tokens

# Embedding pages start after context cache
const ARENA_OFFSET_EMBEDDINGS :UInt32 = 82432;
const ARENA_EMBEDDING_DIM :UInt32 = 1536;         # text-embedding-3-small
const ARENA_EMBEDDING_BYTES :UInt32 = 6144;       # 1536 * 4 bytes
const ARENA_EMBEDDING_PAGE_BYTES :UInt32 = 8192;  # Padded to 8KB

# Content pages start at 1MB mark (allows ~120 embeddings before content)
const ARENA_OFFSET_CONTENT :UInt32 = 1048576;
const ARENA_CONTENT_PAGE_BYTES :UInt32 = 4096;

# ═══════════════════════════════════════════════════════════════════════════════
# ENTRY TYPES
# ═══════════════════════════════════════════════════════════════════════════════

enum EntryType {
    baseline @0;        # Pre-AI cognitive snapshot
    hypothesis @1;      # User's initial position
    assumption @2;      # Explicit assumption being made
    aiPrompt @3;        # What was sent to AI
    aiResponse @4;      # AI's output (compact reference)
    challenge @5;       # Socratic challenge/question
    reflection @6;      # Post-interaction reflection
    revision @7;        # Changed thinking/position
    synthesis @8;       # Final understanding
}

enum AssumptionStatus {
    unverified @0;      # Not yet tested (amber)
    supported @1;       # Evidence found (green)
    contradicted @2;    # Counter-evidence found (red)
    questioned @3;      # Under active challenge (yellow)
}

# ═══════════════════════════════════════════════════════════════════════════════
# ENTRY DESCRIPTOR (64 bytes, fixed-size for index)
# ═══════════════════════════════════════════════════════════════════════════════
#
# This is the fixed-size descriptor in the entry index.
# Points to variable-size content in content pages.

struct EntryDescriptor {
    # Identity (16 bytes)
    entryId @0 :UInt64;
    parentEntryId @1 :UInt64;

    # Type and status (4 bytes)
    entryType @2 :EntryType;
    assumptionStatus @3 :AssumptionStatus;
    flags @4 :UInt16;
    # Flag bits:
    # 0: wasChallenged
    # 1: wasRevised
    # 2: hasEmbedding
    # 3: contextCacheIncluded

    # Confidence (4 bytes)
    confidenceBefore @5 :Float32;
    confidenceAfter @6 :Float32;

    # Timestamps (16 bytes)
    createdAtNs @7 :Int64;
    updatedAtNs @8 :Int64;

    # Content location (8 bytes)
    contentPageOffset @9 :UInt32;
    contentLength @10 :UInt32;

    # Embedding location (8 bytes)
    embeddingPageOffset @11 :UInt32;
    importanceScore @12 :Float32;  # 0.0 - 1.0

    # CWF cache location (4 bytes)
    cwfCacheOffset @13 :UInt16;
    cwfCacheLength @14 :UInt16;
}

# ═══════════════════════════════════════════════════════════════════════════════
# FULL ENTRY (variable-size, stored in content pages)
# ═══════════════════════════════════════════════════════════════════════════════

struct Entry {
    # Descriptor fields repeated for self-contained reading
    descriptor @0 :EntryDescriptor;

    # Variable-length content
    content @1 :Text;
    contentCompact @2 :Text;  # Token-optimized version for CWF

    # For assumptions: evidence tracking
    supportingEvidence @3 :List(Text);
    contradictingEvidence @4 :List(Text);

    # Cross-references
    referencesEntryIds @5 :List(UInt64);

    # Rich metadata (optional)
    metadata @6 :EntryMetadata;
}

struct EntryMetadata {
    # For AI responses
    modelId @0 :Text;
    promptTokens @1 :UInt32;
    completionTokens @2 :UInt32;

    # For challenges
    challengeType @3 :ChallengeType;
    challengeAnswered @4 :Bool;

    # For revisions
    previousContent @5 :Text;
    revisionReason @6 :Text;
}

enum ChallengeType {
    devilsAdvocate @0;
    blindSpotExplorer @1;
    feynmanTutor @2;
    logicAuditor @3;
}

# ═══════════════════════════════════════════════════════════════════════════════
# SESSION HEADER (stored at arena offset 0)
# ═══════════════════════════════════════════════════════════════════════════════

struct SessionHeader {
    # Magic and version
    magic @0 :UInt32;
    schemaVersion @1 :UInt32;

    # Session identity
    sessionId @2 :Data;  # UUID bytes
    userId @3 :Data;     # UUID bytes

    # Session metadata
    title @4 :Text;
    purpose @5 :Text;
    sessionType @6 :SessionType;

    # Status
    status @7 :SessionStatus;
    createdAtNs @8 :Int64;
    updatedAtNs @9 :Int64;
    closedAtNs @10 :Int64;

    # Cognitive metrics (computed)
    baselineCaptured @11 :Bool;
    challengeCount @12 :UInt32;
    reflectionCount @13 :UInt32;
    acceptanceRate @14 :Float32;  # 0.0 - 1.0

    # Arena allocation state
    entryCount @15 :UInt32;
    embeddingPageCount @16 :UInt32;
    contentPageCount @17 :UInt32;
    totalBytes @18 :UInt64;
}

enum SessionType {
    exploration @0;
    analysis @1;
    creation @2;
    review @3;
    learning @4;
}

enum SessionStatus {
    active @0;
    closed @1;
    archived @2;
}

# ═══════════════════════════════════════════════════════════════════════════════
# COGNITIVE WIRE FORMAT (CWF)
# ═══════════════════════════════════════════════════════════════════════════════
#
# CWF is a token-optimized text format for AI context.
# Generated from Cap'n Proto structures, cached in arena.
#
# Format:
# ```
# SESSION|<title>|<type>|<purpose>
# BASELINE|<content>|<confidence>
# HYPO|<content>|<confidence>
# ASMP|<status>|<content>
# CHAL|<type>|<question>
# REFL|<content>
# ```
#
# Token savings: ~60% vs JSON
# Generation: On-demand from Entry structures or pre-cached

struct CwfConfig {
    # Which entry types to include
    includeBaseline @0 :Bool = true;
    includeHypothesis @1 :Bool = true;
    includeAssumptions @2 :Bool = true;
    includeChallenges @3 :Bool = true;
    includeReflections @4 :Bool = true;
    includeAiResponses @5 :Bool = false;  # Usually too long

    # Truncation limits
    maxContentLength @6 :UInt32 = 200;
    maxEntriesPerType @7 :UInt32 = 5;

    # Total budget
    maxTotalTokens @8 :UInt32 = 2000;
}

# ═══════════════════════════════════════════════════════════════════════════════
# ASSUMPTION GRAPH (for logic map visualization)
# ═══════════════════════════════════════════════════════════════════════════════

struct AssumptionNode {
    entryId @0 :UInt64;
    statement @1 :Text;
    status @2 :AssumptionStatus;
    confidence @3 :Float32;
    dependsOn @4 :List(UInt64);  # Parent assumption IDs
    supportedBy @5 :List(UInt64);  # Evidence entry IDs
    contradictedBy @6 :List(UInt64);  # Counter-evidence entry IDs
    challengeCount @7 :UInt32;
    lastChallengedAtNs @8 :Int64;
}

struct AssumptionGraph {
    nodes @0 :List(AssumptionNode);
    rootHypothesisId @1 :UInt64;
    totalNodes @2 :UInt32;
    verifiedCount @3 :UInt32;
    contradicatedCount @4 :UInt32;
    questionedCount @5 :UInt32;
}

# ═══════════════════════════════════════════════════════════════════════════════
# COGNITIVE METRICS
# ═══════════════════════════════════════════════════════════════════════════════

struct CognitiveMetrics {
    # Time period
    periodStartNs @0 :Int64;
    periodEndNs @1 :Int64;

    # Autonomy metrics
    sessionsWithBaseline @2 :UInt32;
    totalSessions @3 :UInt32;
    autonomyScore @4 :Float32;  # baseline / total

    # Reflection metrics
    reflectionEntries @5 :UInt32;
    avgReflectionDepth @6 :Float32;  # word count proxy

    # Challenge metrics
    challengesIssued @7 :UInt32;
    challengesEngaged @8 :UInt32;

    # Acceptance metrics
    aiResponsesTotal @9 :UInt32;
    aiResponsesModified @10 :UInt32;
    aiResponsesAccepted @11 :UInt32;
    creativeDivergence @12 :Float32;  # modified / total

    # Assumption metrics
    assumptionsCreated @13 :UInt32;
    assumptionsTested @14 :UInt32;
    assumptionsOverturned @15 :UInt32;

    # Composite score
    csiScore @16 :Float32;  # 0-100 Cognitive Sustainability Index
}

# ═══════════════════════════════════════════════════════════════════════════════
# MCP TOOL MESSAGES
# ═══════════════════════════════════════════════════════════════════════════════

struct McpRequest {
    tool @0 :McpTool;
    sessionId @1 :Data;
    payload @2 :Data;  # Tool-specific Cap'n Proto message
}

enum McpTool {
    sessionCreate @0;
    sessionGetContext @1;
    entryAdd @2;
    entrySearchSimilar @3;
    assumptionCreate @4;
    assumptionChallenge @5;
    assumptionUpdateStatus @6;
    metricsGetCsi @7;
    metricsGetDriftSignals @8;
}

struct McpResponse {
    success @0 :Bool;
    errorCode @1 :UInt32;
    errorMessage @2 :Text;
    payload @3 :Data;  # Tool-specific response
}

# ═══════════════════════════════════════════════════════════════════════════════
# EMBEDDING OPERATIONS
# ═══════════════════════════════════════════════════════════════════════════════

struct EmbeddingRequest {
    entryId @0 :UInt64;
    content @1 :Text;
    model @2 :Text;  # "text-embedding-3-small"
}

struct EmbeddingResult {
    entryId @0 :UInt64;
    embedding @1 :List(Float32);  # 1536 dimensions
    model @2 :Text;
    promptTokens @3 :UInt32;
}

struct SimilarityQuery {
    queryEmbedding @0 :List(Float32);
    topK @1 :UInt32 = 5;
    minSimilarity @2 :Float32 = 0.5;
    entryTypeFilter @3 :List(EntryType);
}

struct SimilarEntry {
    entryId @0 :UInt64;
    similarity @1 :Float32;
    content @2 :Text;
    entryType @3 :EntryType;
}
