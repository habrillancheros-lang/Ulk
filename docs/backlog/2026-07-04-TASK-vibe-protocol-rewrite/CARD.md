---
title: W4 — vibe-protocol.md mono-provider + sweep des références
type: task
status: todo
issue: 246
assigned: task-runner
description: Réécrire _shared/multi-provider-protocol.md en _shared/vibe-protocol.md (un seul provider secondaire — Mistral Vibe) et sweeper toutes les références — agents, CLAUDE.md, README, install-reference, site.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-milestone-vibe-wave]]"
  - "[[2026-07-04-CHORE-purge-gemini-vertex]]"
  - "[[2026-07-04-CHORE-purge-codex-agents-md-vibe]]"
priority: high
effort: M
tags: [protocole, vibe, docs, sweep, vibe-wave]
---

# W4 — `_shared/vibe-protocol.md`

`multi-provider-protocol.md` (Codex + Gemini + Vibe + Vertex) devient
`vibe-protocol.md` — un seul provider secondaire, documenté à fond depuis
l'analyse vidéo terrain.

## Contenu du nouveau protocole

- [ ] **Vue d'ensemble** : source canonique `framework/agents/**` → compilée
      vers Vibe via `ulk export --target vibe` (schéma simplifié, 1 flèche)
- [ ] **Discovery** : `AGENTS.md` à la racine + `.vibe/agents/*.toml` —
      ⚠️ encart **trusted folder** : Vibe ne lit `AGENTS.md` que si le dossier
      est trusté ; bug de lecture suspecté (observé sur modèles cloud ET locaux
      dans la vidéo) → toujours vérifier avec un prompt témoin
- [ ] **Mapping outils** Claude Code ↔ Vibe (reprendre la colonne Vibe de
      l'ancienne table : `read_file`, `write_file`, `edit_file`, `glob`,
      `search_files`, `run_command`, `web_search`, `fetch_url` ; `Task` →
      remote agent dispatch via ACP ; `!` background maintenu chez Vibe)
- [ ] **Mapping modèles** (aligné sur W3 — une seule table, W3 y renvoie)
- [ ] **Format TOML** des sous-agents (schéma généré, header GENERATED)
- [ ] **Mode programmatique** : `vibe -p "<prompt>" --output json` — le JSON
      parsable/validable pour automations (routines, n8n, harvey cross — W5)
- [ ] **`.vibe/plans/`** : plans horodatés générés par le mode plan — gitignorés (W5)
- [ ] **Vibe Code (cloud)** : teleport d'une session CLI vers le cloud, remote
      agents, monitoring mobile — mention, pas d'intégration ulk pour l'instant
- [ ] **Attentes & limites** (issues de la vidéo, datées 2026-07) : tool calling
      moins mature (re-exploration LS post-plan → bruit contexte), hallucinations
      constatées (lien réécrit, mauvais fichier édité), implémentation ~5 min sur
      une petite feature, modèles locaux Ollama non recommandés (10× plus lents)
- [ ] **Invariants** : reprendre tels quels les 10 invariants base-rules de
      l'ancien protocole
- [ ] Supprimer `multi-provider-protocol.md`

## Sweep des références (liste recensée le 2026-07-04)

- [ ] `framework/agents/audit/73-harvey.md` — `extends: _shared/multi-provider-protocol.md`
      + prose l.250-251 → `vibe-protocol.md`
      (seul agent avec ce `extends:` — sargeras 45 ne cite AGENTS.md que comme
      fichier de conventions générique à auditer, l.182/l.428 : ne pas toucher)
- [ ] `framework/agents/CLAUDE.md` — ligne de table `multi-provider-protocol.md`
- [ ] `CLAUDE.md` (racine) — § « Multi-LLM Support (V6) » → § « Mistral Vibe (V7) » :
      commande export, table mapping réduite, lien protocole
- [ ] `.claude/rules/install-reference.md` — mentions export multi-LLM
- [ ] `README.md`, `site/src/content/docs/cli.md`
- [ ] Sweep final : `grep -rn "multi-provider" --include="*.md" framework/ CLAUDE.md .claude/ site/src/`
      → zéro hors archives/audits
- [ ] `node framework/cheatheet/generate-registry.cjs` + `check-doc-counts.cjs` verts
      (le champ `extends` est agrégé dans registry.json)
- [ ] Golden tests agents : `node --test framework/tests/agents-golden.test.mjs`

## Critères de done

- [ ] `_shared/vibe-protocol.md` existe et couvre les 9 sections ci-dessus
- [ ] `multi-provider-protocol.md` supprimé, zéro référence orpheline
- [ ] Budget : protocole ≤ 250 lignes (l'ancien faisait 249 pour 4 providers — un seul provider doit tenir plus court, viser ~150)
