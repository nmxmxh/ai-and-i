# AI&I Technical Appendix: Zero-Copy Cognitive Architecture

```text
Status: v0.1 Research Draft
Date: 2026-04-26
Classification: Innovation Documentation
```

---

## The Core Insight

Traditional AI context management suffers from a fundamental inefficiency: **serialize to JSON, transmit to AI, discard**. Every interaction re-serializes the same data, re-tokenizes the same text, and re-embeds the same content.

AI&I introduces the **Cognitive Arena**—a zero-copy memory architecture that:

1. Stores thinking in binary (Cap'n Proto) with no serialization overhead
2. Pre-computes token-optimized text (CWF) and caches it in-arena
3. Stores embeddings contiguously for SIMD-friendly similarity search
4. Shares memory across processes (Go backend, MCP server, WASM visualization)

---

## Architecture: The Cognitive Arena

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│                        COGNITIVE ARENA (SharedArrayBuffer)                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────────────┐  │
│  │     Header      │  │     Epochs      │  │       Entry Index           │  │
│  │    256 bytes    │  │    256 bytes    │  │        16 KB                │  │
│  │                 │  │                 │  │   256 × 64-byte descriptors │  │
│  │  Magic: "AANI"  │  │  Atomic i32[]   │  │   Fixed-size, random access │  │
│  │  Version: 1     │  │  Lock-free sync │  │                             │  │
│  │  Session meta   │  │                 │  │   [entryId|type|offsets...] │  │
│  └─────────────────┘  └─────────────────┘  └─────────────────────────────┘  │
│           │                   │                         │                   │
│           └───────────────────┼─────────────────────────┘                   │
│                               │                                             │
│  ┌────────────────────────────▼────────────────────────────────────────┐    │
│  │                     CONTEXT CACHE (64KB)                            │    │
│  │                                                                     │    │
│  │   Pre-computed CWF (Cognitive Wire Format) text                     │    │
│  │   Ready for AI consumption without serialization                    │    │
│  │                                                                     │    │
│  │   SESSION|Market Analysis|analysis|Evaluate competitor positioning  │    │
│  │   BASELINE|I believe the main threat is...|0.7                      │    │
│  │   HYPO|Their pricing strategy will...|0.6                           │    │
│  │   ASMP|U|Competitor pricing is static                               │    │
│  │   CHAL|blind_spot|What about switching costs?                       │    │
│  │   REFL|The AI data showed pricing changes...                        │    │
│  │                                                                     │    │
│  │   ~15,000 tokens @ 4.3 chars/token average                          │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                               │                                             │
│  ┌────────────────────────────▼────────────────────────────────────────┐    │
│  │                   EMBEDDING PAGES (~1MB region)                     │    │
│  │                                                                     │    │
│  │   ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐                   │    │
│  │   │ Entry 0 │ │ Entry 1 │ │ Entry 2 │ │ Entry 3 │ ...               │    │
│  │   │ 6KB vec │ │ 6KB vec │ │ 6KB vec │ │ 6KB vec │                   │    │
│  │   │ f32×1536│ │ f32×1536│ │ f32×1536│ │ f32×1536│                   │    │
│  │   └─────────┘ └─────────┘ └─────────┘ └─────────┘                   │    │
│  │                                                                     │    │
│  │   Contiguous storage enables SIMD cosine similarity                 │    │
│  │   ~120 embeddings before content region                             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                               │                                             │
│  ┌────────────────────────────▼────────────────────────────────────────┐    │
│  │                    CONTENT PAGES (variable)                         │    │
│  │                                                                     │    │
│  │   4KB pages containing Cap'n Proto Entry messages                   │    │
│  │   Zero-copy access via pointer arithmetic                           │    │
│  │                                                                     │    │
│  │   ┌──────────────────────────────────────────────────────────────┐  │    │
│  │   │ Entry { descriptor, content: "I believe...", metadata... }  │  │    │
│  │   └──────────────────────────────────────────────────────────────┘  │    │
│  │   ┌──────────────────────────────────────────────────────────────┐  │    │
│  │   │ Entry { descriptor, content: "The main risk...", ... }      │  │    │
│  │   └──────────────────────────────────────────────────────────────┘  │    │
│  │                                                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Zero-Copy Data Flow

### Traditional Approach (What We're Avoiding)

```text
User writes entry
       │
       ▼
┌─────────────────┐
│ Go struct       │ ──serialize──▶ JSON ──store──▶ PostgreSQL
└─────────────────┘
       │
       │ (Every AI request)
       ▼
┌─────────────────┐
│ Load from DB    │ ──deserialize──▶ Go struct ──serialize──▶ JSON
└─────────────────┘                                    │
                                                       ▼
                                              ┌─────────────────┐
                                              │ Tokenize        │
                                              │ (Claude API)    │
                                              └─────────────────┘

Total operations per AI request:
- 1 DB query
- 1 JSON deserialize
- 1 JSON serialize
- 1 tokenization

With 50 entries: 50 deserialize + 50 serialize = 100 operations
```

### Cognitive Arena Approach

```text
User writes entry
       │
       ▼
┌─────────────────┐
│ Cap'n Proto     │ ──zero-copy write──▶ Arena (SharedArrayBuffer)
│ Entry           │                            │
└─────────────────┘                            │
       │                                       │
       │ (Incremental)                         ▼
       │                            ┌─────────────────────────┐
       └──────────────────────────▶ │ CWF Cache Update        │
                                    │ (Append one line)       │
                                    │ "BASELINE|content|0.7"  │
                                    └─────────────────────────┘

AI Request:
       │
       ▼
┌─────────────────────────────────┐
│ Read CWF Cache directly         │ ──no serialization──▶ Claude API
│ (pointer to arena offset)       │
└─────────────────────────────────┘

Total operations per AI request:
- 0 DB queries (arena in memory)
- 0 deserialize
- 0 serialize (CWF pre-computed)
- 1 tokenization (unavoidable)

With 50 entries: 0 operations (CWF already cached)
```

---

## CWF: Cognitive Wire Format

### Design Principles

1. **Columnar, not nested**: No braces, brackets, or quotes
2. **Pipe-delimited**: Single character separator, tokenizes efficiently
3. **Type-prefixed**: Entry type is first field for easy parsing
4. **Truncation-aware**: Designed for graceful truncation

### Format Specification

```text
CWF := Line*
Line := EntryLine | SessionLine
SessionLine := "SESSION" "|" Title "|" Type "|" Purpose
EntryLine := TypeCode "|" StatusOrConfidence "|" Content

TypeCode := "BASELINE" | "HYPO" | "ASMP" | "PROMPT" | "RESP"
          | "CHAL" | "REFL" | "REV" | "SYNTH"

StatusOrConfidence := Float | AssumptionStatus
AssumptionStatus := "U" | "S" | "C" | "Q"  # Unverified, Supported, Contradicted, Questioned
```

### Token Efficiency Comparison

```text
JSON (typical AI context):
─────────────────────────────────────────────────────────────────────────
{
  "session": {
    "title": "Market Analysis for Q3",
    "type": "analysis",
    "purpose": "Evaluate competitor positioning"
  },
  "entries": [
    {
      "type": "baseline",
      "content": "I believe the main threat is Company Y because of their pricing",
      "confidence": 0.7
    },
    {
      "type": "hypothesis",
      "content": "Their pricing strategy will undercut us",
      "confidence": 0.6
    },
    {
      "type": "assumption",
      "status": "unverified",
      "content": "Competitor pricing is static"
    }
  ]
}

Tokens: ~180 (estimated)
─────────────────────────────────────────────────────────────────────────

CWF (same data):
─────────────────────────────────────────────────────────────────────────
SESSION|Market Analysis for Q3|analysis|Evaluate competitor positioning
BASELINE|I believe the main threat is Company Y because of their pricing|0.7
HYPO|Their pricing strategy will undercut us|0.6
ASMP|U|Competitor pricing is static

Tokens: ~75 (estimated)
Savings: ~58%
─────────────────────────────────────────────────────────────────────────
```

### CWF Generation (Go)

```go
// CwfBuilder generates token-optimized context from arena entries
type CwfBuilder struct {
    arena      *CognitiveArena
    config     CwfConfig
    buffer     *strings.Builder
    tokenCount int
}

func (b *CwfBuilder) Build() string {
    b.buffer.Reset()
    b.tokenCount = 0

    // Session header
    header := b.arena.Header()
    b.writeLine("SESSION", header.Title, header.SessionType, header.Purpose)

    // Iterate entry index (zero-copy access)
    for i := uint32(0); i < b.arena.EntryCount(); i++ {
        desc := b.arena.EntryDescriptor(i)  // Direct pointer arithmetic

        if !b.shouldInclude(desc.EntryType) {
            continue
        }

        // Use compact content if available
        content := b.arena.EntryCompactContent(i)
        if content == "" {
            content = b.truncate(b.arena.EntryContent(i), b.config.MaxContentLength)
        }

        b.writeEntry(desc, content)

        if b.tokenCount >= int(b.config.MaxTotalTokens) {
            break
        }
    }

    return b.buffer.String()
}

func (b *CwfBuilder) writeEntry(desc *EntryDescriptor, content string) {
    switch desc.EntryType {
    case EntryTypeBaseline:
        b.writeLine("BASELINE", content, fmt.Sprintf("%.1f", desc.ConfidenceBefore))
    case EntryTypeHypothesis:
        b.writeLine("HYPO", content, fmt.Sprintf("%.1f", desc.ConfidenceBefore))
    case EntryTypeAssumption:
        status := assumptionStatusCode(desc.AssumptionStatus)
        b.writeLine("ASMP", status, content)
    case EntryTypeChallenge:
        b.writeLine("CHAL", content)
    case EntryTypeReflection:
        b.writeLine("REFL", content)
    }
    b.tokenCount += estimateTokens(content) + 5  // +5 for type/delimiters
}

func (b *CwfBuilder) writeLine(fields ...string) {
    b.buffer.WriteString(strings.Join(fields, "|"))
    b.buffer.WriteByte('\n')
}
```

---

## Embedding Arena: SIMD-Friendly Vector Storage

### Memory Layout

```text
EMBEDDING REGION (starting at offset 82432)
┌────────────────────────────────────────────────────────────────────────────┐
│ Page 0 (8KB)                                                               │
│ ┌────────────────────────────────────────────────────────────────────────┐ │
│ │ float32[1536] = 6144 bytes                                             │ │
│ │ [0.0234, -0.0891, 0.0456, ..., 0.0123]                                  │ │
│ │                                                                        │ │
│ │ Padding: 2048 bytes (alignment to 8KB boundary)                        │ │
│ └────────────────────────────────────────────────────────────────────────┘ │
├────────────────────────────────────────────────────────────────────────────┤
│ Page 1 (8KB)                                                               │
│ ┌────────────────────────────────────────────────────────────────────────┐ │
│ │ float32[1536] = 6144 bytes                                             │ │
│ │ [0.0891, 0.0234, -0.0567, ..., -0.0345]                                 │ │
│ └────────────────────────────────────────────────────────────────────────┘ │
├────────────────────────────────────────────────────────────────────────────┤
│ ...                                                                        │
└────────────────────────────────────────────────────────────────────────────┘
```

### SIMD Cosine Similarity (Go with AVX2)

```go
//go:noescape
func cosineSimilarityAVX2(a, b *float32, n int) float32

// SimilaritySearch finds top-k similar entries using SIMD
func (a *CognitiveArena) SimilaritySearch(query []float32, topK int) []SimilarEntry {
    results := make([]SimilarEntry, 0, topK)

    // Direct pointer to embedding region
    embedBase := a.buffer[ArenaOffsetEmbeddings:]
    queryPtr := &query[0]

    for i := uint32(0); i < a.EmbeddingCount(); i++ {
        offset := i * ArenaEmbeddingPageBytes
        embPtr := (*float32)(unsafe.Pointer(&embedBase[offset]))

        // SIMD cosine similarity
        similarity := cosineSimilarityAVX2(queryPtr, embPtr, 1536)

        if similarity > minSimilarity {
            results = append(results, SimilarEntry{
                EntryID:    a.EntryDescriptor(i).EntryId,
                Similarity: similarity,
            })
        }
    }

    // Sort by similarity descending
    sort.Slice(results, func(i, j int) bool {
        return results[i].Similarity > results[j].Similarity
    })

    if len(results) > topK {
        results = results[:topK]
    }

    return results
}
```

### Fallback: PostgreSQL pgvector for Persistence

The arena is ephemeral (session lifetime). For persistent storage and cross-session search:

```sql
-- Sync arena embeddings to PostgreSQL on session close
INSERT INTO journal_entries (public_id, content, embedding, ...)
SELECT
    gen_random_uuid(),
    arena_content,
    arena_embedding::vector(1536),
    ...
FROM unnest($1::text[], $2::vector[])
    AS t(arena_content, arena_embedding);

-- Cross-session semantic search
SELECT
    e.id,
    e.content,
    1 - (e.embedding <=> $1) AS similarity
FROM journal_entries e
WHERE e.user_id = $2
  AND e.embedding IS NOT NULL
ORDER BY e.embedding <=> $1
LIMIT 10;
```

---

## MCP Integration: Zero-Copy Tool Protocol

### Message Flow

```text
┌─────────────┐                    ┌─────────────┐                    ┌─────────────┐
│   Claude    │                    │ MCP Server  │                    │  Cognitive  │
│   Desktop   │                    │   (Go)      │                    │   Arena     │
└──────┬──────┘                    └──────┬──────┘                    └──────┬──────┘
       │                                  │                                  │
       │  tool_call: aai.session.context  │                                  │
       │─────────────────────────────────▶│                                  │
       │                                  │                                  │
       │                                  │  Read CWF cache directly         │
       │                                  │─────────────────────────────────▶│
       │                                  │                                  │
       │                                  │◀─────────────────────────────────│
       │                                  │  string_view (no copy)           │
       │                                  │                                  │
       │◀─────────────────────────────────│                                  │
       │  CWF text (already tokenized)    │                                  │
       │                                  │                                  │
```

### MCP Server Implementation

```go
// McpHandler provides Claude with access to Cognitive Arena
type McpHandler struct {
    arena *CognitiveArena
}

func (h *McpHandler) HandleToolCall(ctx context.Context, call *mcp.ToolCall) (*mcp.ToolResult, error) {
    switch call.Name {
    case "aai.session.context":
        // Direct arena access - no serialization
        cwf := h.arena.CwfCache()
        return &mcp.ToolResult{
            Content: []mcp.Content{{Type: "text", Text: cwf}},
        }, nil

    case "aai.entry.add":
        var params struct {
            Type    string `json:"type"`
            Content string `json:"content"`
        }
        json.Unmarshal(call.Arguments, &params)

        // Write directly to arena
        entryID := h.arena.AddEntry(EntryType(params.Type), params.Content)

        // Invalidate CWF cache (will regenerate on next read)
        h.arena.InvalidateCwfCache()

        return &mcp.ToolResult{
            Content: []mcp.Content{{Type: "text", Text: fmt.Sprintf("Entry %d added", entryID)}},
        }, nil

    case "aai.entry.search_similar":
        var params struct {
            Query string `json:"query"`
            TopK  int    `json:"top_k"`
        }
        json.Unmarshal(call.Arguments, &params)

        // Get embedding for query (external API call)
        queryEmbed := h.getEmbedding(ctx, params.Query)

        // SIMD similarity search in arena
        results := h.arena.SimilaritySearch(queryEmbed, params.TopK)

        // Return as CWF
        var cwf strings.Builder
        for _, r := range results {
            cwf.WriteString(fmt.Sprintf("SIMILAR|%.2f|%s\n", r.Similarity, r.Content))
        }

        return &mcp.ToolResult{
            Content: []mcp.Content{{Type: "text", Text: cwf.String()}},
        }, nil
    }

    return nil, fmt.Errorf("unknown tool: %s", call.Name)
}
```

---

## Progressive Context Loading

### Three-Layer Context Budget

```text
┌─────────────────────────────────────────────────────────────────────────┐
│                     LAYER 1: Active Session (~2K tokens)                │
│                                                                         │
│   From: CWF Cache (zero-copy read from arena)                           │
│   Contains:                                                             │
│   - Session header                                                      │
│   - Current baseline & hypothesis                                       │
│   - Active assumptions (status indicators)                              │
│   - Last 3-5 exchanges                                                  │
│                                                                         │
│   Always included. No database queries.                                 │
├─────────────────────────────────────────────────────────────────────────┤
│                     LAYER 2: Relevant Memory (~1K tokens)               │
│                                                                         │
│   From: pgvector similarity search                                      │
│   Contains:                                                             │
│   - Top 3 semantically similar past entries                             │
│   - Related assumptions from other sessions                             │
│                                                                         │
│   Loaded on-demand via tool call.                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                     LAYER 3: User Profile (~500 tokens)                 │
│                                                                         │
│   From: Redis cache (TTL: 5 minutes)                                    │
│   Contains:                                                             │
│   - Cognitive patterns summary                                          │
│   - Common assumption types                                             │
│   - CSI trend indicator                                                 │
│                                                                         │
│   Cached, rarely changes.                                               │
├─────────────────────────────────────────────────────────────────────────┤
│                     LAYER 4: On-Demand Expansion                        │
│                                                                         │
│   From: Tool calls when Claude needs more detail                        │
│   Contains:                                                             │
│   - Full entry content (when referenced)                                │
│   - Complete AI response text (usually truncated)                       │
│   - Historical session context                                          │
│                                                                         │
│   Only loaded when explicitly requested.                                │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Performance Characteristics

### Memory Budget per Session

| Component | Size | Notes |
| ----------- | ------ | ------- |
| Header + Epochs | 512 bytes | Fixed |
| Entry Index | 16 KB | 256 entries max |
| CWF Cache | 64 KB | ~15K tokens |
| Embeddings (100 entries) | 800 KB | 8KB per embedding page |
| Content (100 entries) | ~400 KB | Average 4KB per entry |
| **Total per session** | **~1.3 MB** | Fits in L3 cache |

### Latency Comparison

| Operation | Traditional | Cognitive Arena |
| ----------- | ------------- | ----------------- |
| Add entry | 5-10ms (DB write) | <100μs (arena write) |
| Get context for AI | 50-100ms (DB + serialize) | <1μs (pointer read) |
| Similarity search (100 entries) | 10-20ms (pgvector) | <500μs (SIMD in-arena) |
| Session load | 100-200ms (full deserialize) | <10ms (mmap arena file) |

### Token Savings

| Scenario | JSON Tokens | CWF Tokens | Savings |
| ---------- | ------------- | ------------ | --------- |
| 5 entries | ~200 | ~80 | 60% |
| 20 entries | ~800 | ~300 | 62% |
| 50 entries | ~2000 | ~750 | 62% |
| Full session (100 entries) | ~4000 | ~1500 | 62% |

---

## Implementation Phases

### Phase 1: PostgreSQL + CWF Generation

- Standard PostgreSQL storage
- CWF generated on-demand (not cached)
- Proves token efficiency

### Phase 2: Arena Memory Management

- Cap'n Proto schema compilation
- Arena allocation and entry management
- CWF cache in arena

### Phase 3: Embedding Arena

- SIMD cosine similarity
- Hybrid search (arena + pgvector)
- Cross-session retrieval

### Phase 4: SharedArrayBuffer (Browser)

- WASM visualization of assumption graph
- Real-time arena updates
- Zero-copy between Go and browser

---

## References

### Research Sources

- [Cap'n Proto Zero-Copy Architecture](https://capnproto.org/)
- [Real Zero-Copy: Technical Autopsy](https://dev.to/rafacalderon/real-zero-copy-a-technical-autopsy-of-capn-proto-and-the-serialization-fallacy-3n64)
- [TOON vs JSON Token Efficiency](https://medium.com/@sudhakar.sfsp/fewer-tokens-same-data-toon-vs-json-for-llm-token-efficiency-81647eeb6dfb)
- [PostgreSQL pgvector Guide](https://calmops.com/database/postgresql/postgresql-vector-search-pgvector-complete-guide-2026/)
- [Chrome DevTools Token Optimization](https://developer.chrome.com/blog/designing-devtools-efficient-token-usage)

### Foundation References

- `foundation/runtime-sdk/protocols/system/v1/runtime_shared_arena.capnp`
- `foundation/runtime-sdk/protocols/system/v1/runtime_buffer.capnp`
- `inos_v1/protocols/schemas/ml/v1/model.capnp` (KnowledgeGraph patterns)

---

```text
┌─────────────────────────────────────────────────────────────────────────┐
│                                                                         │
│   "The fastest serialization is no serialization.                       │
│    The most efficient token is the one you don't send.                  │
│    The best memory is the one that helps you think."                    │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```
