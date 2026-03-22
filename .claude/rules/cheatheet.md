---
paths:
  - "cheatheet/**"
---

# Cheatheet Module Rules

## Generated Files (Never Edit Manually)
- `cheatheet/ulk.md` — Always regenerate via `node cheatheet/generate-unified-docs.js`

## Key Commands

```bash
node cheatheet/generate-unified-docs.js   # Regenerate ulk.md
cd cheatheet && ./serve.sh [port]          # Test locally (default: 8000)
gh workflow run deploy.yml                 # Trigger deployment
```

## When Adding Sources
1. Edit `generate-unified-docs.js` — add to `sources[]` array
2. Add content section in the `content` template string
3. Test: `node cheatheet/generate-unified-docs.js`
4. Verify: `cd cheatheet && ./serve.sh` → http://localhost:8000

## When Modifying Generator
Always test locally before committing.

## Version Sync
Keep version synchronized:
1. `generate-unified-docs.js` — Line 40: `version: "X.Y.Z"`
2. `README.md` — Badge section
3. Generated `ulk.md` frontmatter (auto-updated)

## Architecture
- YAML frontmatter stripped by index.html before markdown rendering
- Nord theme (dark/light via system preference)
- IBM Plex fonts, marked.js rendering
- Fully static — no server-side processing
- No package.json — intentionally vanilla Node.js

## Troubleshooting
- Generator fails: check Node >= 14.0.0, logo files at repo root, sources[] URLs
- Pages not updating: check Actions tab, workflow permissions (contents: read, pages: write)
- Local server: `chmod +x serve.sh`, or `python3 -m http.server 8000`
