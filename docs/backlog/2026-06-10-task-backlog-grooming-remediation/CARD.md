---
title: Grooming backlog — remédiation de l'audit 2026-06-10
type: task
status: todo
priority: medium
assigned: Mathieu Drouet
created: 2026-06-10
edited: 2026-06-10
source: "Audit backlog 2026-06-10 (session Fable 5) — 88 cartes relues, croisées avec roster post-archivage, git et faru-protocol"
related: framework/agents/_shared/faru-protocol.md, 2026-05-21-FEAT-usage-integration, 2026-06-08-FEATURE-SITE-PANTHEON-REFONTE, 2026-06-01-FEAT-backlog-grooming-routine
description: Porte les findings de l'audit backlog du 2026-06-10 - santé globale très bonne (76 done / 8 cancelled / 3 ouvertes, zéro zombie todo) mais les 2 cartes ouvertes les plus anciennes sont désynchronisées de la réalité et la conformité faru dérive (39 types hors-spec, 3 statuts non officiels, pas de convention d'archive).
---

# Grooming backlog — remédiation audit 2026-06-10

## Findings (état au 2026-06-10, 88 cartes)

**Santé globale : très bonne.** 76 done · 8 cancelled · 1 defer · 1 blocked · 1 wip · 1 done récent (fable). Aucune carte `todo` zombie — le flux se vide réellement.

### 🟠 Cartes ouvertes désynchronisées

| Carte | Problème |
|-------|----------|
| `2026-05-21-FEAT-usage-integration` (blocked) | Cible **Killbill (56)** et **Context Audit (55)**, archivés le 2026-06-09 (killbill → picsou, context-audit retiré). Inexécutable si le blocage se lève. `blocked_by` = événement externe sans condition de vérification ni responsable. |
| `2026-06-08-FEATURE-SITE-PANTHEON-REFONTE` (wip) | Parle de **98 agents** (roster = 77) ; les 9 Sphères citent des archivés : rodin (absorbé par benjamin), friday, killbill, cutkiller. Critères tous décochés (dont 2 marqués « déjà présent ✅ »), `edited:` figé à la création malgré du travail landé (Wikimedia, DA Arcana, fix roster lot E). |

### 🟡 Conformité faru

- **Types hors-spec (39 cartes)** : protocole = `task · spec · kata · milestone` ; backlog contient `feature` (22), `ops` (7), `fix` (4), `feat` (4), `chore`, `research`, `skills-radar-report`. `feat`/`feature` coexistent.
- **Statuts hors-spec** : `cancelled` (8), `blocked` (1), `defer` (1) — absents de `todo · wip · done`. Extensions utiles, non officialisées.
- **Casse des slugs** : `FEATURE-` / `FEAT-` / `OPS-` / `task-` mélangés.
- **`edited:` manquant** sur 13 cartes (lots 2026-05-23 → 2026-05-28).
- **3 taxonomies de priorité** : P0-P3 (~17) · high/medium/low/critical (~60) · vide (5).

### 🟡 Pas de convention d'archive

84/88 cartes terminales restent dans le backlog actif — bruit pour tout agent qui scanne `docs/backlog/` (godspeed, bruce, loki). Le roster a `_archived/`, le backlog non : la convention manque, pas l'exécution.

### ✅ Modèle à suivre

`2026-06-01-SPEC-declarative-workflows` (defer) : `reopen_when` mesurable, décision datée, périmètre clair — le standard à exiger de toute carte blocked/defer.

## Actions (par ordre de levier)

1. **Mettre à jour la carte pantheon** : 98→77 agents, purger les archivés des Sphères (rodin, friday, killbill, cutkiller), cocher les critères réellement acquis, dater `edited:`.
2. **Re-statuer `usage-integration`** : `blocked` → `defer` avec `reopen_when` vérifiable (« `/usage` natif disponible dans Claude Code stable ») + re-scope vers picsou (56) et gandalf (34).
3. **Étendre `faru-protocol.md`** : officialiser les types `feature · fix · ops · chore · research` dans `cardCategories` (trancher `feat` vs `feature` → `feature`), officialiser les statuts `cancelled · blocked · defer` (avec `reopen_when` requis pour blocked/defer).
4. **Définir la convention d'archive backlog** : `docs/backlog/_archived/` (miroir du roster), critère = terminal depuis > 30 jours ; câbler dans la routine grooming (`2026-06-01-FEAT-backlog-grooming-routine`) et le scan godspeed.
5. **Normalisation légère** (même passe que 4) : compléter les 13 `edited:` manquants, unifier la priorité sur high/medium/low (mapper P0→critical/high, P1→high, P2→medium, P3→low), ne **pas** renommer les dossiers existants (l'historique git prime sur l'esthétique des slugs — règle à inscrire dans le protocole).

## Addendum 2026-06-10 (audit backlog·release·TUI — `docs/audits/backlog-release-tui-2026-06-10.md`)

6. **Re-statuer `2026-05-18-task-ulk-180-homebrew-cask`** : `done` avec 100 % des critères décochés et zéro code (pas de .app/DMG/notarisation/cask) — passer en `cancelled` (si le cask macOS est abandonné au profit de la formule CLI GoReleaser) ou `todo` re-scopée. Trancher la confusion cask app ≠ formula CLI.
7. **Note « superseded » sur `2026-05-31-OPS-MIGRATE-SITE-COOLIFY`** : contredite par la remédiation sargeras lot E (commit `0fbe665`, GitHub Pages rétabli comme cible unique du site). Documenter : Pages = site, VPS = binaires (`releases.regrets.app`).
8. **Fusionner `SPEC.md` dans le CARD.md** de `2026-06-01-SPEC-declarative-workflows` (violation « un dossier = un CARD.md unique »).
9. **Micro-fixes sargeras restants** (#5, #6, #10) : exemple mort `code-auditor` → `vision` dans `context-protocol.md:77` · mockups orphelins « 98 agents » dans `site/public/mockups/pantheon-*.html` (à traiter avec la sync pantheon, action 1) · purge/LFS des JPG bruts de l'historique git (M, à planifier séparément si lourd).

## Critères d'acceptation

- [ ] Carte pantheon synchronisée avec le roster 77 et le travail landé
- [ ] `usage-integration` en `defer` avec `reopen_when` + scope picsou/gandalf
- [ ] `faru-protocol.md` : types et statuts étendus documentés
- [ ] Convention d'archive backlog documentée + câblée dans la routine grooming
- [ ] 0 carte sans `edited:` · 1 seule taxonomie de priorité · slugs existants intouchés
- [ ] ULK-180 re-statuée · note superseded sur OPS-MIGRATE-SITE-COOLIFY · SPEC.md satellite fusionné · micro-fixes sargeras #5/#6 appliqués
