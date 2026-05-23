---
paths:
  - "framework/cheatheet/**"
---

# Cheatheet Module Rules

## Generated Files (Never Edit Manually)
- `framework/agents/registry.json` — regenerate via `node framework/cheatheet/generate-registry.cjs`
- `framework/commands/` — regenerate via `node framework/cheatheet/generate-commands.cjs`
- `framework/commands-<tool>/` — opt-in, generated via `--target=<tool>` (gitignored)

## Key Commands

```bash
node framework/cheatheet/generate-registry.cjs                # Regenerate agents/registry.json + registry.md
node framework/cheatheet/generate-commands.cjs                # Default → framework/commands/ (Claude Code)
node framework/cheatheet/generate-commands.cjs --target=cursor # → framework/commands-cursor/ (gitignored)
node framework/cheatheet/generate-commands.cjs --target=claude,cursor # multiple targets
node framework/cheatheet/generate-commands.cjs --dry-run      # simulate without writing
```

## When Adding an Agent
1. Create the agent `.md` file in the appropriate `agents/` subfolder
2. Run `node framework/cheatheet/generate-registry.cjs` to update `framework/agents/registry.json`
3. Run `node framework/cheatheet/generate-commands.cjs` to update `framework/commands/`
4. Both scripts are auto-run by `install.sh`

## When Modifying Generators
Always test locally before committing. Non-regression check :
```bash
node framework/cheatheet/generate-commands.cjs
git diff --stat framework/commands/   # must be empty
```

## Architecture (depuis 2026-05-19)

Le générateur applique le pattern adapter (inspiré d'OpenSpec / Fission-AI, MIT) :

```
generate-commands.cjs                  ← entrypoint (orchestrateur)
├── lib/parse-agent.cjs                ← .md → CommandContent (tool-agnostique)
└── adapters/
    ├── claude.cjs                     ← passthrough verbatim (défaut, comportement historique)
    ├── cursor.cjs                     ← réécrit frontmatter pour Cursor (proof-of-concept)
    └── <futur>.cjs                    ← Codex, Windsurf, Copilot…
```

Chaque adapter implémente :
- `toolId` — identifiant string
- `getOutputRoot()` — chemin relatif au repo root
- `getFilePath(content, hints)` — destination finale du fichier
- `formatFile(content)` — contenu du fichier (frontmatter + body)

**Hints de layout** (Claude-spécifique, autres adapters peuvent les ignorer) :
- `mirror` — préserve la subdir (analyze/, deploy/, frontend/, test/, vps/)
- `flatten` — aplatit dans agents/
- `root-alias` — alias à la racine (ex : bruce.md)

Pour ajouter un nouveau tool target :
1. Créer `framework/cheatheet/adapters/<tool>.cjs` exportant `{ adapter }`
2. Ajouter le dossier de sortie au `.gitignore` (sauf si officiel)
3. Tester : `node framework/cheatheet/generate-commands.cjs --target=<tool>`
4. Aucune modification au générateur central n'est nécessaire

## No dependencies policy
- Pas de `package.json`, pas de `node_modules` — Node.js vanilla
- Tout adapter doit rester sans dépendance externe
