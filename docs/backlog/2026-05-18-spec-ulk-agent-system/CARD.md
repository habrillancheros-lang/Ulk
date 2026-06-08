---
title: Spec — système d'agents ulk (§6 spec.md)
type: spec
status: done
assigned: shuri
description: Catalogue des 87 agents, subagents persistants, protocoles partagés, distribution opus/sonnet
created: 2026-05-18
edited: 2026-05-18
links:
  - "[[2026-05-18-spec-ulk-core]]"
  - "[[2026-05-18-spec-ulk-roadmap]]"
priority: high
effort: M
tags: [spec, ulk, agents, architecture]
spec: ulk-agent-system
---

# Spec — système d'agents ulk

> Condensé de `spec.md` §6 (2026-04-29).
> Document complet archivé dans `docs/_archive/07-spec-legacy-2026-05-18/spec.md`.

## 1. Point d'entrée principal

**Bruce (25)** — Orchestrateur PM. Auto-détecte l'état du projet via Godspeed, orchestre les autres agents.

| Commande | Action |
|----------|--------|
| `go` | Action la plus logique selon le contexte |
| `status` | Relance Godspeed diagnostic |
| `next` | Prochaine tâche dans todo.md |
| `fix` | Dispatche Robocop |
| `audit` / `audit all` | Audit code / audits parallèles |
| `ship` | Blackemperor mode=ship |
| `sync` | Brigitte (Notion/Linear) |

## 2. Agents principaux (racine)

| # | Agent | Modèle | Mission |
|---|-------|--------|---------|
| 00 | Godspeed | sonnet | Diagnostic projet (stack, état, suggestions) |
| 01 | Shuri | sonnet | Pipeline doc : spec → todo → sync locale |
| 04 | Task-runner | sonnet | Exécution et suivi de tâches depuis todo.md |
| 05 | Vision | sonnet | Audit code 8 dimensions + simplification |
| 08 | 2b3 | sonnet | Checkpoint fin de session (diff → conformité → commit) |
| 09 | Friday | sonnet | Docs manager : context.md + organisation /docs |
| 11 | Robocop | opus | Détective et fixeur d'erreurs |
| 16 | Strange | opus | Documentation inversée depuis code source |
| 17 | Agamotto | opus | Reverse design system (Figma/Pencil → tokens) |
| 18 | Blackemperor | opus | Orchestrateur 5 modes (audit/legacy/release/review/ship) |
| 25 | Bruce | opus | Point d'entrée principal — PM orchestrateur |
| 34 | Gandalf | sonnet | Gardien santé contexte (50% rule, hygiène session) |
| 45 | Sargeras | opus | Audit omniscient 10 axes, métriques, verdict |
| 46 | Rodin | opus | Interlocuteur socratique anti-chambre d'écho |
| 50 | Tony | opus | Ingénieur en chef : brief → stack + architecture |
| 52 | ED-209 | opus | Audit sécurité 10 axes OWASP |
| 53 | Routine | sonnet | Architecte cloud routines autonomes |
| 54 | CI Guard | sonnet | Auto-fix CI/CD — failing workflows |
| 55 | Context Audit | sonnet | Health score contexte 0-100, token waste |
| 56 | Killbill | sonnet | Cost killer — killswitch Vercel/GitHub/Neon |
| 57 | Xavier | sonnet | Vérificateur contexte de travail |
| 58 | Stark | opus | Designer en chef (brief → design system via Hue) |
| 59 | Alex | opus | Conseiller-auditeur musitech |
| 60 | Agathe | opus | DA garante du goût, design system, mise en page |
| 61 | Mathieu | opus | Senior Product Strategist |
| 62 | Frodo | sonnet | Auditeur générationnel (5 cohortes) |
| 63 | Jean-Claude | sonnet | Agent support virtuel (GitHub Issues + Linear) |
| 64 | Benjamin | opus | Devil's advocate & due diligence lens |

## 3. Agents spécialisés (sous-dossiers)

**Frontend (15-frontend/)** — 7 agents :
- `00-orchestrateur` · `01-brique` (Figma → shadcn) · `02-frontend-qa` · `03-visual-auditor` · `04-backoffice-auditor` · `05-svg-analyzer` · `06-pencil-generator`

**Analyseurs de stack (10-analyze/)** — 5 agents : Astro, Next.js, Nuxt, SPIP, SwiftUI

**Déploiement (11-deploy/)** — 5 agents : Vercel, Netlify, Cloudflare, Docker, AWS

**Tests (12-test/)** — 2 agents : Unit (Jest/Vitest), E2E (Playwright/Cypress)

**VPS (agents-vps/)** — 17+ agents (suite optionnelle)

## 4. Subagents persistants (.claude/agents/)

11 subagents avec `memory: local` :

| Subagent | Persiste |
|----------|----------|
| bruce | État projet, stack, dernière/prochaine tâche |
| godspeed | Cache diagnostic (expire au prochain commit) |
| gandalf | % contexte, alertes, recommandations |
| task-runner | Vélocité, adjustements catégories, blockers |
| 2b3 | Issues récurrents, taux de succès simplification |
| strange | État analyse, lacunes, documents générés |
| isaac | Décisions API, plateformes cibles, signing |
| andreide | Stack web, source API, form factors Android |
| tony | Stacks préférées, historique projets |
| xavier | Index global projets connus, mismatches |

Stockage : `~/.claude/agent-memory-local/<agent-name>/`

## 5. Protocoles partagés (_shared/)

36 fichiers dans `framework/agents/_shared/`. Principaux :

| Fichier | Usage |
|---------|-------|
| `base-rules.md` | Règles communes, formats, conventions scoring |
| `context-hygiene-protocol.md` | 4 règles : `/rewind`, `/clear`, sub-agents, `/compact` |
| `context-protocol.md` | Passage contexte inter-agents (-30% tokens) |
| `model-policy.md` | Critères opus vs sonnet + assignation courante |
| `memory-protocol.md` | Vault loop : MEMORY.md → docs/_memory/ |
| `faru-protocol.md` | Mode documentaire faru (défaut depuis 2026-05-18) |
| `managed-agents-protocol.md` | Portage agents vers cloud Anthropic |
| `design-source-protocol.md` | docs/design.md source de vérité unique |
| `context-manifest-protocol.md` | Budget contexte par agent (ULK-CM1) |

## 6. Distribution modèles (politique courante)

| Modèle | Agents | Critère |
|--------|--------|---------|
| **opus + effort: xhigh** | 20 agents | Orchestrateurs, audits exhaustifs, génération specs |
| **haiku + effort: low** | 3 agents | Godspeed, Gandalf, Tools-checker (scanners read-only) |
| **sonnet** (défaut) | 64 agents | Tâches focalisées, audits ciblés |

**Variable interdite** : `CLAUDE_CODE_SUBAGENT_MODEL` (écraserait les `model:` frontmatter).

## 7. Philosophie CLI-first (mapping canonique)

```
CLI disponible     → l'utiliser (0 tokens)
CLI absent + MCP   → utiliser le MCP
Ni l'un ni l'autre → informer l'utilisateur
```

MCPs incompressibles (pas de CLI viable) : Figma, Linear, shadcn registry.

CLIs qui remplacent un MCP : `gh` (GitHub) · `vercel` (Vercel) · `neonctl` (Neon) · `notion` (Notion).
