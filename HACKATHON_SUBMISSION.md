# AI&I Hackathon Submission

---

## Selected Hackathon Problem Statement

**Build for what's next**

---

## Project Description

**AI&I: Cognitive Symbiosis Engine**

### The Problem (Simple Version)

When you use AI, you're getting smarter answers but potentially becoming a lazier thinker.

Think about it: Before Google Maps, you remembered directions. Before calculators, you could do mental math. Before AI, you thought through problems yourself.

AI is different because it doesn't just handle simple tasks - it handles complex thinking. And when you outsource complex thinking, you risk losing the ability to do it yourself.

**The pattern:**

1. You have a question
2. You ask Claude immediately
3. You accept the answer
4. You never develop your own perspective

Over time, this creates "cognitive atrophy" - your thinking muscles weaken from lack of use.

### The Solution (Simple Version)

AI&I is like a gym for your mind when using AI.

**The core idea:** Before you ask Claude anything, write down what YOU think first.

That's it. That simple act changes everything:

- You discover what you actually know (or don't)
- You notice your hidden assumptions
- You have something to compare against Claude's response
- You can see where you were right, wrong, or limited

**The Four Features:**

| Feature | What It Does | Why It Matters |
|---------|--------------|----------------|
| **Baseline Capture** | Records your initial thoughts with a confidence level (0-100%) | Creates a "before" snapshot so you can measure growth |
| **Assumption Tracking** | Surfaces the beliefs underlying your thinking | Assumptions are invisible until examined |
| **Socratic Challenges** | AI asks YOU tough questions instead of giving answers | Builds thinking strength, not answer dependency |
| **CSI Score** | Measures your intellectual autonomy (0-100) | Gamifies cognitive growth over time |

### The Four Socratic Challenges

Instead of just answering your questions, Claude can challenge your thinking:

1. **Devil's Advocate** - Argues against your position, even if it's correct
2. **Blind Spot Explorer** - Asks what you might be missing or overlooking
3. **Feynman Tutor** - Tests if you can explain your reasoning simply
4. **Logic Auditor** - Checks your argument for logical gaps

Example:

- **You write:** "I think our product is losing to competitors on price"
- **Devil's Advocate asks:** "What if your competitors are losing money on every sale? What if customers would pay more for better quality?"

This builds the thinking muscle instead of atrophying it.

### The CSI Score (Cognitive Symbiosis Index)

A score from 0-100 measuring how well you're maintaining intellectual autonomy:

| Component | What It Measures |
|-----------|------------------|
| **Autonomy** | Do you think before asking AI? |
| **Reflection** | Do you reconsider after AI responds? |
| **Challenge** | Do you seek opposing viewpoints? |
| **Divergence** | Does your thinking differ from AI's? |

**Goal:** Not to reject AI, but to use it while staying intellectually strong.

---

## Technical Innovation: CWF (Cognitive Wire Format)

### The Problem It Solves

Claude has a context window (the amount of text it can "see" at once). Every token you send costs money and uses capacity. JSON is verbose - all those quotes, brackets, and field names add up.

When you have a journal with dozens of entries, session metadata, and assumption tracking, JSON becomes wasteful.

### What CWF Does

CWF is a pipe-delimited text format designed specifically for cognitive journal data.

**Standard JSON:**

```json
{
  "session": {
    "id": "abc-123",
    "title": "Q3 Strategy Review",
    "type": "analysis",
    "baseline_captured": true
  },
  "entries": [
    {
      "type": "baseline",
      "content": "I believe our enterprise position is strong",
      "confidence": 0.75,
      "timestamp": "2024-01-15T10:30:00Z"
    },
    {
      "type": "assumption",
      "content": "SMB needs differ fundamentally from enterprise",
      "status": "unverified",
      "timestamp": "2024-01-15T10:32:00Z"
    }
  ]
}
```

**CWF Equivalent:**

```
SESSION|Q3 Strategy Review|analysis|true
BASELINE|I believe our enterprise position is strong|0.75
ASSUMPTION|U|SMB needs differ fundamentally from enterprise
```

### The Numbers (Verified)

| Metric | JSON | CWF + Brotli | Savings |
|--------|------|--------------|---------|
| Storage Size | 3,195 bytes | 684 bytes | **78%** |
| Token Count | ~180 tokens | ~90 tokens | **50%** |
| Parse Time | ~2ms | ~0.5ms | **75%** |

**How we verified:** 31 automated tests including:

- Round-trip encoding/decoding
- SHA256 integrity verification
- Random data fuzzing
- Real-world session data

### Why Brotli?

We tested three compression options:

| Algorithm | Compression | Speed | Best For |
|-----------|-------------|-------|----------|
| None | 0% | Instant | Debugging |
| Gzip | 65% | Fast | Compatibility |
| **Brotli** | **78%** | Medium | Production |

Brotli wins because:

1. Higher compression ratio (designed by Google for web)
2. Fast decompression (slow compression is fine - we do it once)
3. Built into Go standard library

### CWF Format Specification

```
# Session header
SESSION|{title}|{type}|{baseline_captured}

# Entry types (one per line)
BASELINE|{content}|{confidence}
HYPOTHESIS|{content}|{confidence}
ASSUMPTION|{U|S|C|Q}|{content}
CHALLENGE|{type}|{content}
REFLECTION|{content}
AI_RESPONSE|{model}|{content}

# Status codes
U = Unverified
S = Supported
C = Contradicted
Q = Questioned
```

---

## MCP Integration (Model Context Protocol)

### What Is MCP?

MCP is Anthropic's protocol for connecting external tools and data to Claude Desktop. It lets Claude access information and capabilities beyond the conversation window.

### How AI&I Uses MCP

We built an MCP server that makes your cognitive journal available to Claude:

```
Your Cognitive Journal (PostgreSQL)
         |
         v
   AI&I Backend (Go API)
         |
         v
   MCP Server (stdio transport)
         |
         v
   Claude Desktop
```

### Available Tools

When Claude Desktop connects to AI&I via MCP:

| Tool | What Claude Can Do |
|------|-------------------|
| `get_context` | Read your session context in CWF format |
| `create_session` | Start a new cognitive journal session |
| `add_entry` | Record a baseline, hypothesis, or assumption |
| `request_challenge` | Ask for a Socratic challenge |
| `get_csi_score` | Check your cognitive symbiosis index |

### Why This Matters

Traditional AI integrations require copy-paste. MCP creates seamless integration:

**Before (without MCP):**

1. Open your journal
2. Copy relevant context
3. Paste into Claude
4. Get response
5. Manually update journal

**After (with MCP):**

1. Ask Claude anything
2. Claude automatically has your cognitive context
3. Responses are informed by your baseline beliefs
4. Journal updates automatically

The journal becomes invisible infrastructure - always there, never in the way.

### Configuration

Add to Claude Desktop's `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "ai-and-i": {
      "command": "/path/to/ai-and-i-mcp",
      "args": ["--db-url", "postgresql://localhost/aii"]
    }
  }
}
```

---

## Public GitHub Repository

```
https://github.com/nmxmxh/ai-and-i
```

---

## Demo Video

```
[YouTube URL - 3 minute walkthrough]
```

**Video Timeline:**

| Time | Scene | Content |
|------|-------|---------|
| 0:00-0:25 | Problem | "AI makes us intellectually lazy" |
| 0:25-0:35 | Solution | AI&I logo and tagline |
| 0:35-0:45 | Hero | "Your thoughts. Then Claude's." |
| 0:45-1:05 | Baseline | Capture beliefs before AI |
| 1:05-1:25 | Assumptions | Status tracking (U/S/C/Q) |
| 1:25-1:50 | Challenges | Four Socratic challenge types |
| 1:50-2:10 | CSI Score | Cognitive Symbiosis Index |
| 2:10-2:30 | CWF | 78% storage savings |
| 2:30-2:45 | MCP | Claude Desktop integration |
| 2:45-3:00 | Closing | CTA and GitHub |

---

## Thoughts and Feedback on Building with Opus 4.7

### What Worked Well

**1. Deep Context Understanding**

Opus maintained coherent understanding across our entire codebase: Go backend, React frontend, and MCP server. It remembered architectural decisions from hours earlier without explicit reminders.

**2. Format Design**

When designing CWF, Opus suggested the pipe-delimited approach after we explained our constraints. It reasoned about token efficiency at the format level - understanding that `|` is one token but `": "` is three.

**3. Test-First Development**

Opus wrote 31 tests for CWF before we asked. It proactively suggested edge cases:

- Empty fields
- Unicode content
- Maximum field lengths
- Malformed input handling

**4. Refactoring Confidence**

Switching from gzip to Brotli mid-development was seamless. Opus identified all affected code paths, updated tests, and even caught a buffer reuse bug we would have missed.

### Feedback for Anthropic

**1. Temperature Removal**

The removal of the temperature parameter was initially confusing. Clearer migration documentation would help.

**2. MCP Examples**

Building the MCP server required trial and error. More complete examples showing:

- Proper response formats
- Error handling patterns
- Testing strategies

**3. Long Session Context**

After ~4 hours of continuous development, we needed to re-ground context occasionally. Our solution: `.claude-context` files with project state summaries.

### Overall

Opus 4.7 felt like a genuine collaborator. The irony isn't lost on us - we built a tool to prevent cognitive atrophy while relying heavily on AI. But that's exactly the point: we thought first, captured our baselines, and used AI to challenge and enhance our thinking.

The 'I' in AI&I never faded. It grew stronger.

---

## Did You Use Claude Managed Agents? If So, How?

**Yes - MCP Server Integration**

We built a custom MCP server that integrates AI&I directly with Claude Desktop.

### What This Enables

**1. Automatic Context Loading**

When a user opens Claude Desktop with AI&I configured, their cognitive journal is automatically available. Claude knows:

- Their baseline beliefs
- Tracked assumptions and their statuses
- Session history and patterns
- Current CSI score

**2. Tool Exposure**

Claude can perform AI&I operations directly:

```
User: "I think our pricing is too high for SMB"

Claude: I see from your journal that you've captured this as a baseline
belief with 70% confidence. Before I share my perspective, let me ask:
What evidence led you to this conclusion?

[Claude used: request_challenge with type="feynman_tutor"]
```

**3. CWF Context Injection**

The MCP server serves pre-compressed CWF context, achieving 78% savings in every conversation.

### Architecture

```
PostgreSQL (Journal Data)
    |
    v
Go Backend (REST API)
    |
    v
MCP Server (stdio transport)
    |
    +-- list_tools: Exposes AI&I capabilities
    +-- call_tool: Executes journal operations
    +-- get_context: Returns CWF-formatted context
    |
    v
Claude Desktop (Native Integration)
```

### Why MCP Was the Right Choice

AI&I's value comes from Claude having context about your thinking. Traditional API integrations would require users to copy-paste context manually. MCP makes the cognitive journal invisible infrastructure - always there, enhancing every conversation.

This is true cognitive symbiosis: your thinking and Claude's capabilities, seamlessly integrated.

---

## Team

**OVASABI STUDIOS**

Building tools for cognitive enhancement, not cognitive replacement.

---

## Links

- GitHub: <https://github.com/ovasabi/ai-and-i>
- Demo Video: [YouTube URL]
- Landing Page: [Deployed URL]
