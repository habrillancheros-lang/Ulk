---
title: "feat(mistral): porter l'agent verify vers .vibe/agents/verify.toml"
type: feature
status: done
completed: 2026-05-25
priority: high
created: 2026-05-25
edited: 2026-06-04
source: docs/reports/audit-summary-20260525.md (W1)
---

# feat(mistral): porter verify vers Mistral Vibe

## Problème

`verify` est porté côté Gemini (`.gemini/agents/verify.md`) mais absent côté Mistral (`.vibe/agents/` n'a que 5 agents). `CLAUDE.md` (section Multi-LLM) annonce « 6 agents portés » sans nuance → contradiction doc ↔ réalité.

## Tasks

- [ ] Créer `.vibe/agents/verify.toml` (model `mistral-small-3-1`, alias sonnet) en portant le prompt de `.gemini/agents/verify.md` / `framework/agents/session/65-verify.md`
- [ ] Vérifier que `ulk export --target mistral` le copie bien (copie par lecture de répertoire — automatique)
- [ ] Confirmer la cohérence de la doc CLAUDE.md / multi-provider-protocol.md

## Requirements

- Parité Gemini/Mistral sur les 6 agents portés, OU documentation explicite de la limitation Mistral
