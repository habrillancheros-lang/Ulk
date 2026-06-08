# Contributing to ulk

Thank you for your interest in contributing to ulk!

## Ways to contribute

- **New agents** — Add a specialized agent for a use case not yet covered
- **Improve existing agents** — Sharpen prompts, fix drifts, add modes
- **Community skills** — Contribute skills for frameworks or design systems
- **Bug reports** — Open an issue if an agent misbehaves

---

## Créer un agent en 5 minutes

### 1 — Choisir un numéro

Le prochain numéro disponible est **59**. Consultez `framework/agents/CLAUDE.md` pour la liste des trous à ne pas réutiliser (02-03, 13-14, 19-20, 22-23, 28-30, 33, 37).

### 2 — Choisir la catégorie

```
framework/agents/
  audit/        # Audits (sargeras, vision, ed209…)
  docs/         # Documentation (shuri, friday…)
  orchestrators/ # Orchestrateurs (bruce, blackemperor…)
  session/      # Session (godspeed, 2b3, robocop…)
  sync/         # Synchronisation (brigitte, bifrost…)
  frontend/     # Frontend (brique, stark…)
  mobile/       # Mobile (isaac, andreide…)
  deploy/       # Déploiement
  test/         # Tests
  analyze/      # Analyse de stack
  routines/     # Routines planifiées
```

### 3 — Frontmatter minimal

```yaml
---
name: mon-agent
type: custom-command
description: |
  Ce que fait l'agent en 2-3 phrases.
  Mots-clés qui déclenchent l'invocation.
tools: Read, Glob, Grep, Bash, Write
model: sonnet
phase: review
invocation: /ulk:mon-agent or "mon-agent" or "déclencheur naturel"
extends:
  - _shared/base-rules.md
---
```

**Règle `model`** : `sonnet` par défaut. `opus` uniquement pour les orchestrateurs ou l'analyse multi-fichiers complexe.

### 4 — Corps de l'agent

```markdown
# Mon-agent — Description courte

> Référence : `_shared/base-rules.md`

Tu es [nom], [rôle en une phrase].

## Phase 1 — Exploration

[Instructions claires pour la phase 1]

## Phase 2 — Génération

[Instructions pour la phase 2]

## Output

Fichier généré : `docs/[categorie]/[nom]-YYYY-MM-DD.md`
```

### 5 — Regénérer le registre

```bash
node framework/cheatheet/generate-registry.cjs
```

### Checklist avant PR

- [ ] Frontmatter complet (name, type, description, tools, model, phase, invocation)
- [ ] `extends: _shared/base-rules.md` présent
- [ ] Numéro unique (pas dans les trous, pas déjà utilisé)
- [ ] Catégorie correcte (éviter `specials/` sauf inclassable)
- [ ] Corps avec au moins 2 phases distinctes
- [ ] Output documenté (quel fichier, quel format)
- [ ] `generate-registry.cjs` relancé et `registry.md` committé

---

## Commit style

```
feat(agents): add NN-myagent — short description
fix(agents): correct drift in 01-shuri invocation
docs: update CLAUDE.md agent count
chore: regenerate registry after agent move
```

## Running tests

```bash
npm test                     # All packages
go test ./framework/cli/...  # CLI Go tests
./install.sh --check         # CLI + Skills diagnostic
```

## CI — checks locaux (pas de GitHub Actions)

Le projet n'utilise **pas** de GitHub Actions. Tous les checks tournent en local :

- **pre-commit** (`scripts/hooks/pre-commit`, installé par `npm install`) : Biome lint,
  hardcode-check, credits drift (`generate-credits.cjs --check`).
- **Tests** : `npm test` + `go test ./framework/cli/...` à lancer avant de pousser.
- **Release** : `scripts/release.sh vX.Y.Z` (GoReleaser local — voir la commande).
- **Mises à jour de deps** : `npm outdated` + `go list -u -m all` (pas de bot auto).

## Portabilité (Cursor, Aider, Codex)

Voir `docs/guides/portability.md` pour adapter les agents à d'autres outils.

## Code of Conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md).

## Questions

Open an issue or start a Discussion on GitHub.
