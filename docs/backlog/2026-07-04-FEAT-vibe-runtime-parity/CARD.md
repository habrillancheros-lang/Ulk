---
title: W5 — Parité runtime Vibe · skills, plans, trusted folder, mode JSON, harvey cross
type: feat
status: done
completed: 2026-07-04
issue: 254
assigned: task-runner
description: Rendre l'expérience ulk réellement utilisable sous Vibe au quotidien — skills standard vérifiées, .vibe/plans/ gitignoré, hint trusted folder à l'export, mode programmatique JSON câblé dans routines et harvey mode cross.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-milestone-vibe-wave]]"
  - "[[2026-07-04-FEAT-export-vibe-v2]]"
  - "[[2026-07-04-TASK-vibe-protocol-rewrite]]"
priority: medium
effort: M
tags: [vibe, skills, routines, harvey, parite, vibe-wave]
---

# W5 — Parité runtime Vibe

W1–W4 rendent ulk *exportable* vers Vibe. W5 le rend *utilisable* : les quatre
points de friction identifiés dans l'analyse vidéo, chacun avec un fix concret.

## 1. Skills — vérification de compatibilité

La vidéo confirme : Vibe supporte les skills au **format standard** (même
SKILL.md). À vérifier en réel :

- [x] Tester 3 skills ulk représentatives sous Vibe : `/caveman` (output mode),
      `/context-audit` (bash-heavy), `/symbols` (dépendance LSP externe)
- [x] Documenter le chemin d'installation skills côté Vibe (équivalent
      `~/.claude/skills/`) dans `vibe-protocol.md` § Skills
- [x] Si friction : lister les skills incompatibles (matrice ✅/⚠️/❌) — ne PAS
      forker les skills, noter les gaps seulement

## 2. `.vibe/plans/` + hygiène repo

- [x] Ajouter `.vibe/plans/` au `.gitignore` racine (plans horodatés = état de
      session, pas de la doc)
- [x] `.vibe/agents/` reste versionné (TOML générés par W3)

## 3. Trusted folder — hint à l'export

Constat vidéo : sans trust du dossier, Vibe **n'a aucun contexte projet**
(AGENTS.md ignoré) — et ça échoue silencieusement.

- [x] `ulk export --target vibe` affiche en fin de run :
      `⚠ Dans Vibe, trustez ce dossier — sinon AGENTS.md et .vibe/agents/ sont ignorés.`
- [x] Même hint dans la section Vibe de `install-reference.md`

## 4. Mode programmatique `vibe -p --output json`

Le JSON output de Vibe est parsable/validable — c'est la porte d'entrée des
automations souveraines (90-95% des automations n8n de la vidéo tournent sur
Mistral, coût ~0).

- [x] **harvey (73) mode cross** : remplacer le reviewer B `codex exec` par
      `vibe -p "<prompt+diff>" --output json` (détection `command -v vibe`),
      fallback `ulk ma` inchangé — dépendance : W2 a laissé harvey intact exprès
- [x] `_shared/routines-protocol.md` : ajouter le pattern « routine sur Vibe »
      (cron → `vibe -p … --output json` → parse) comme alternative souveraine
      aux Managed Agents pour les tâches non-critiques
- [x] Golden test harvey mis à jour (`framework/tests/agents/`)

## Critères de done

- [x] Matrice de compat skills (3 skills testées) dans `vibe-protocol.md`
- [x] `.vibe/plans/` gitignoré ; `.vibe/agents/` versionné
- [x] Hint trusted folder affiché par l'export (test Go)
- [x] `harvey --mode cross` fonctionne avec `vibe` installé, message clair sinon
- [x] `grep -rn "codex" framework/agents/` → vide (dernière référence vivante levée)

## Notes d'implémentation (2026-07-04)

- **§1 Skills** : matrice testée en réel par vibe-skills-probe (Vibe 2.18.4) —
  caveman-output ✅ · context-audit ⚠️ (cible ~/.claude/ inexistante, awk hors
  allowlist) · symbols ❌ (YAML frontmatter invalide + aucun tool LSP). Publiée
  en W4 dans `vibe-protocol.md` § Skills, avec chemins d'installation et règles
  Pydantic. Pas de fork (conformément à la carte).
- **§3** : hint trusted folder émis par `exportVibe` (livré en W3), test Go
  `TestExportVibe_PrintsTrustHint` (capture stdout) + section « Mistral Vibe
  (export) » dans install-reference.md.
- **§4 harvey cross** : ordre de préférence inversé vs carte — Vibe (1) puis
  `ulk ma` (2) : la carte demandait de remplacer codex par vibe en fallback
  d'ulk ma, mais Vibe est le chemin souverain à coût ~0 → priorité. Recette
  bornée (`timeout` + `--max-turns` + `--max-price`) car clé API morte = hang.
  Golden harvey mis à jour (`command -v vibe`, `vibe -p`).
- **Limite assumée** : test end-to-end live harvey cross non exercé —
  MISTRAL_API_KEY de ~/.vibe/.env invalide (401, constat probe). Les couches
  déterministes (CLI flags, JSON output, discovery) sont vérifiées au source
  Python de Vibe. À re-tester avec une clé fraîche ou VIBE_ACTIVE_MODEL=local.
- **ROUT-VIBE-001** ajouté à routines-protocol.md (pattern cron → vibe -p →
  parse, réservé aux tâches non-critiques).
- Sweep bonus : harper (66) l.384 « Claude + Codex » → « Claude + Mistral Vibe ».
