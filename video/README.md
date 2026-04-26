# AI&I Demo Video

3-minute product walkthrough for the Cognitive Symbiosis Engine.

## Files

- `hyperframes.json` - Project configuration
- `hyperframes.yaml` - Alternative YAML config
- `hyperframes-script.md` - Full narration script with scene descriptions
- `compositions/ai-and-i-demo.html` - HTML composition with GSAP animations

## Rendering

### Preview in browser

```bash
cd video
npx hyperframes preview compositions/ai-and-i-demo.html
```

### Render to MP4

```bash
npx hyperframes render hyperframes.json -o ai-and-i-demo.mp4
```

### Quick render (lower quality, faster)

```bash
npx hyperframes render hyperframes.json -o ai-and-i-demo.mp4 --quality draft
```

## Timeline

| Scene | Time | Content |
|-------|------|---------|
| Problem | 0:00-0:25 | Hook - AI makes us lazy |
| Solution | 0:25-0:35 | AI&I logo and tagline |
| Hero | 0:35-0:45 | "Your thoughts. Then Claude's." |
| Baseline | 0:45-1:05 | Capture beliefs before AI |
| Assumptions | 1:05-1:25 | Status tracking (U/S/C/Q) |
| Challenges | 1:25-1:50 | Four Socratic challenge types |
| CSI Score | 1:50-2:10 | Cognitive Symbiosis Index |
| CWF | 2:10-2:30 | 78% storage savings |
| MCP | 2:30-2:45 | Claude Desktop integration |
| Closing | 2:45-3:00 | CTA and GitHub |

## Specs

- **Duration**: 3:00 (180 seconds)
- **Resolution**: 1920x1080 (1080p)
- **FPS**: 30
- **Format**: MP4 (H.264)

## Style Guide

- Background: #0A0A0A (near black)
- Primary text: #FAFAFA (near white)
- Accent green: #7A9E7A (supported/positive)
- Accent red: #B87070 (contradicted/problem)
- Accent gold: #C9A227 (questioned)
- Font: JetBrains Mono (headings), Inter (body)
