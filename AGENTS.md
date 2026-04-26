# AI&I - Agent Instructions

> Cognitive Journal for Human-AI Collaboration

## Project Overview

AI&I is a cognitive journal that makes thinking visible. It transforms human-AI interaction from passive consumption into deliberate practice—capturing the full arc of thought before, during, and after every exchange.

**Codename**: Symbiosis Engine

## Architecture

```text
ai-and-i/
├── cmd/
│   ├── server/          # HTTP API server
│   └── mcp/             # MCP server for Claude integration
├── internal/
│   ├── arena/           # Cognitive Arena (zero-copy memory)
│   ├── bootstrap/       # Service wiring
│   ├── config/          # Configuration
│   ├── cwf/             # Cognitive Wire Format (token-efficient)
│   ├── mcp/             # MCP tool implementations
│   ├── server/          # HTTP handlers
│   └── service/
│       ├── journal/     # Sessions, entries, assumptions
│       ├── cognition/   # CSI metrics, drift detection
│       └── embeddings/  # Vector embeddings (OpenAI)
├── api/
│   └── schemas/
│       └── cognitive/v1/  # Cap'n Proto schemas
├── migrations/          # PostgreSQL + pgvector
└── frontend/           # React SPA (journal UI)
```

## Technology Stack

| Layer | Technology |
| ------- | ------------ |
| Database | PostgreSQL 16 + pgvector |
| Cache | Redis |
| Backend | Go 1.22 |
| Frontend | React + Vite + Zustand |
| AI | Claude API (Socratic), OpenAI (embeddings) |
| Serialization | Cap'n Proto (arena), CWF (AI context) |

## Key Concepts

### 1. Cognitive Wire Format (CWF)

Token-optimized text format for AI context. ~60% savings vs JSON.

```text
SESSION|Market Analysis|analysis|Evaluate competitor positioning
BASELINE|I believe the main threat is Company Y...|0.7
HYPO|Their pricing strategy will undercut us|0.6
ASMP|U|Competitor pricing is static
CHAL|blind_spot|What about switching costs?
REFL|The AI data showed pricing changes quarterly...
```

Location: `internal/cwf/cwf.go`

### 2. Entry Types

| Type | Code | Purpose |
| ------ | ------ | --------- |
| baseline | BASELINE | Pre-AI cognitive snapshot |
| hypothesis | HYPO | User's initial position |
| assumption | ASMP | Explicit assumption |
| ai_prompt | PROMPT | What was sent to AI |
| ai_response | RESP | AI's output |
| challenge | CHAL | Socratic question |
| reflection | REFL | Post-interaction reflection |
| revision | REV | Changed thinking |
| synthesis | SYNTH | Final understanding |

### 3. Assumption Status

| Status | Code | Visual |
| -------- | ------ | -------- |
| unverified | U | Amber |
| supported | S | Green |
| contradicted | C | Red |
| questioned | Q | Yellow |

### 4. Cognitive Sustainability Index (CSI)

Composite score (0-100) measuring cognitive health:

- **Autonomy Score**: Sessions with baseline capture
- **Reflection Frequency**: Depth and frequency of reflections
- **Creative Divergence**: Modified vs accepted AI outputs
- **Challenge Engagement**: Socratic challenges engaged
- **Assumption Testing**: Assumptions verified vs created

## Development Commands

```bash
make dev              # Start dev environment
make build            # Build binaries
make test             # Run tests
make lint             # Run linters
make docker-up        # Start containers
make migrate-up       # Run migrations
make capnp            # Generate from Cap'n Proto
```

## API Patterns

### Session Lifecycle

```text
POST   /api/v1/sessions              # Create session
GET    /api/v1/sessions/{id}         # Get session
GET    /api/v1/sessions/{id}/context # Get CWF context for AI
POST   /api/v1/sessions/{id}/close   # Close session
```

### Entry Operations

```text
POST   /api/v1/sessions/{id}/entries # Add entry
GET    /api/v1/entries/{id}          # Get entry
PATCH  /api/v1/entries/{id}/status   # Update assumption status
GET    /api/v1/entries/similar       # Semantic search
```

## MCP Tools

For Claude Desktop integration:

| Tool | Purpose |
| ------ | --------- |
| `aai.session.create` | Create new session |
| `aai.session.context` | Get CWF context |
| `aai.entry.add` | Add journal entry |
| `aai.entry.search_similar` | Semantic search |
| `aai.assumption.challenge` | Generate challenge |
| `aai.assumption.update_status` | Update status |
| `aai.metrics.csi` | Get cognitive metrics |

## Design Aesthetic

**Black and white journal/logbook feel**:

- Palette: Ink Black (#0A0A0A), Paper White (#F5F5F5)
- Accents: Only for assumption status (Amber, Sage, Dusty Red, Olive)
- Typography: JetBrains Mono (data), Inter (UI), iA Writer Quattro (journal)
- Iconography: 16x16 stroke-based, 1.5px weight

## Critical Rules

1. **Baseline Required**: Sessions must start with baseline entry
2. **CWF First**: Use CWF for AI context, not JSON
3. **Vector Everything**: Generate embeddings for semantic search
4. **Track Assumptions**: Every assumption must have status tracking
5. **Measure Drift**: Monitor cognitive reliance patterns

## References

- `DESIGN_SPEC.md` - Full design specification
- `TECHNICAL_APPENDIX.md` - Zero-copy architecture details
- `api/schemas/cognitive/v1/arena.capnp` - Cap'n Proto schemas
- `foundation/docs/coding_practices.md` - Ovasabi coding standards
- `foundation/docs/database_practices.md` - Database patterns
