---
paths:
  - "framework/cheatheet/**"
---

# Cheatheet Module Rules

## Generated Files (Never Edit Manually)
- `framework/agents/registry.json` — regenerate via `node framework/cheatheet/generate-registry.cjs`
- `commands/` — regenerate via `node framework/cheatheet/generate-commands.cjs`

## Key Commands

```bash
node framework/cheatheet/generate-registry.cjs   # Regenerate agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs   # Regenerate commands/ from agents/
```

## When Adding an Agent
1. Create the agent `.md` file in the appropriate `agents/` subfolder
2. Run `node framework/cheatheet/generate-registry.cjs` to update `framework/agents/registry.json`
3. Run `node framework/cheatheet/generate-commands.cjs` to update `commands/`
4. Both scripts are auto-run by `install.sh`

## When Modifying Generators
Always test locally before committing.

## Architecture
- No package.json — intentionally vanilla Node.js, zero dependencies
