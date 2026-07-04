---
title: W1 — Purge Gemini CLI + Vertex AI
type: chore
status: done
completed: 2026-07-04
issue: 274
assigned: task-runner
description: Retirer intégralement le support Gemini CLI et Vertex AI — cibles export, GEMINI.md, .gemini/agents/, génération VERTEX.md, section gcloud ADC, colonnes de mapping — sans toucher aux garde-fous Google Cloud.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-milestone-vibe-wave]]"
priority: high
effort: M
tags: [purge, gemini, vertex, export, cli, vibe-wave]
---

# W1 — Purge Gemini CLI + Vertex AI

ulk est 100% Claude Code + Mistral Vibe. Gemini CLI et Vertex AI (qui n'est que
le canal d'auth entreprise de Gemini) sortent du périmètre de portabilité.

## Périmètre — surfaces à modifier

### CLI Go (`framework/cli/`)

- [x] `cmd/export.go` — retirer les cases `gemini` et `vertex`, les fonctions
      `exportGemini` / `exportVertex`, mettre à jour `Use:`, l'aide, les exemples
      et le message d'erreur `unknown target`
- [x] `cmd/export_test.go` — retirer/adapter les tests Gemini + Vertex
- [x] `cmd/agents.go`, `cmd/install.go`, `internal/installer/catalog.go` —
      sweeper les références (`grep -rn -i "gemini\|vertex" framework/cli/`)
- [x] `go test ./...` vert

### Fichiers générés / maintenus

- [x] Supprimer `GEMINI.md` (racine)
- [x] Supprimer `.gemini/agents/` (6 sous-agents portés)
- [x] Supprimer `VERTEX.md` s'il a été généré (aucune trace au moment de la carte)
- [x] `framework/cheatheet/check-doc-counts.cjs` — retirer `GEMINI.md` de la liste
      des fichiers gardés (l.49) + adapter le commentaire l.37-39 (VERTEX.md)

### Documentation vivante

- [x] `CLAUDE.md` (racine) § Multi-LLM Support — colonnes Gemini/Vertex de la table
      de mapping, ligne `gcloud`/ADC, commande `ulk export --target …`
- [x] `.claude/rules/install-reference.md` — section « gcloud CLI (Google Cloud SDK) —
      opt-in pour Vertex AI ADC » (le flow ADC pour *Gemini via Vertex* sort ;
      l'ADC utilisé par les google-cloud-skills reste documenté dans `gcp-protocol.md`)
- [x] `AGENTS.md` — retirer la mention « Google Gemini CLI (voir aussi GEMINI.md) »
      du header (le repositionnement complet est fait en W2)
- [x] `README.md` — sweep
- [x] `site/src/content/docs/cli.md` — commande export + prose
- [x] `_shared/multi-provider-protocol.md` — **ne pas** réécrire ici (c'est W4) ;
      seulement vérifier qu'aucun lien ne casse entre W1 et W4

## Garde-fous — ne PAS toucher

| Surface | Raison |
|---|---|
| `_shared/gcp-protocol.md`, google-cloud-skills, Developer Knowledge MCP | Google **Cloud** ≠ Gemini CLI — reste pertinent pour les projets utilisateurs |
| Skill `logo-generator` (`GEMINI_API_KEY`) | API d'image generation, pas un CLI de code — **garder** (décision par défaut ; réévaluer si un équivalent souverain apparaît) |
| `docs/_archive/`, `docs/audits/`, `docs/_inbox/`, `docs/research/`, `docs/_memory/` | Historique figé |
| `docs/Building with Claude on Google Cloud.md` | Claude hébergé sur Vertex — hors périmètre |
| Table alias modèles des exports historiques dans le CHANGELOG | Historique |

## Critères de done

- [x] `ulk export --target gemini` et `--target vertex` → erreur explicite « target retiré, voir vibe-protocol »
- [x] `git ls-files | grep -i "gemini\|vertex"` → vide (hors garde-fous)
- [x] `grep -rn -i "gemini\|vertex" framework/cli/ CLAUDE.md README.md site/src/` → vide
- [x] `go test ./...` + `node --test framework/tests/` + `check-doc-counts.cjs` verts
