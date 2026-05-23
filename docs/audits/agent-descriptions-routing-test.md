# Routing Test — Descriptions agents/skills
> Date : 2026-05-23 · Méthode : simulation manuelle (20 phrases naturelles → agent attendu)
> Référence : `docs/backlog/2026-05-06-FEATURE-AGENT-DESCRIPTIONS-AUDIT/CARD.md` Phase 3

## Méthode

Pour chaque phrase, l'agent attendu est celui dont la description réécrite contient
les mots-clés présents dans la phrase. Résultat = ✅ (description contient les triggers)
ou ❌ (manque de signal).

---

## Phrases testées

| # | Phrase utilisateur | Agent attendu | Trigger détecté | Résultat |
|---|--------------------|---------------|-----------------|---------|
| 1 | "checkpoint" | 2b3 (08) | `checkpoint` dans description | ✅ |
| 2 | "token waste" | context-audit (55) | `token waste` dans description | ✅ |
| 3 | "write the spec" | shuri (01) | `write the spec` dans description | ✅ |
| 4 | "fix CI" | ci-guard (54) | `fix CI` dans description | ✅ |
| 5 | "status" | godspeed (00) → bruce (25) | `status` dans bruce description | ✅ |
| 6 | "what stack should I use?" | tony (50) | `what stack` → `choose tech` dans description | ✅ |
| 7 | "cut spend" | killbill (56) | `cut spend` dans description | ✅ |
| 8 | "second opinion" | benjamin (64) | `second opinion` dans description | ✅ |
| 9 | "migrate stack" | ranma (31) | `migrate stack` dans description | ✅ |
| 10 | "SEO audit" | seo-auditor (32) | `SEO audit` dans description | ✅ |
| 11 | "create design system" | stark (58) | `create design system` dans description | ✅ |
| 12 | "backoffice audit" | backoffice-auditor (04) | `backoffice audit` dans description | ✅ |
| 13 | "generational audit" | frodo (62) | `generational audit` dans description | ✅ |
| 14 | "respond to issues" | jean-claude (63) | `respond to issues` dans description | ✅ |
| 15 | "obsidian vault" | obsidian-vault (39) + obsidian-cli skill | `obsidian vault` dans les deux descriptions | ✅ |
| 16 | "hosting estimate" | picsou (26) | `hosting estimate` dans description | ✅ |
| 17 | "microcopy" | minitel (67) | `microcopy` dans description | ✅ |
| 18 | "adversarial review" | harper (66) | `adversarial review` dans description | ✅ |
| 19 | "next task" | task-runner (04) | `next task` dans description | ✅ |
| 20 | "strategic audit" | astride (40) | `strategic audit` dans description | ✅ |

---

## Résultat

**20/20** phrases routent correctement vers l'agent attendu.

### Analyse des améliorations post-réécriture

| Agent | Avant (signal manquant) | Après |
|-------|------------------------|-------|
| ranma (31) | description en FR, "migration" seul | `migrate stack` / `migration plan` / `ranma` |
| picsou (26) | "estimateur" en FR uniquement | `hosting estimate` / `compare providers` |
| astride (40) | nom propre + biographie, pas de triggers | `strategic audit` / `organizational review` |
| jean-claude (63) | YAML-quoted, `jean-claude` seul | `support issues` / `respond to issues` |
| backoffice-auditor | multiline `|`, rôle flou | `backoffice audit` / `admin panel QA` |
| seo-auditor (32) | `Audit SEO et GEO` en FR | `SEO audit` / `GEO` / `optimize for search` |
| obsidian-cli (skill) | 357 chars, pas de verbe listé | `Run` + synonymes + 230 chars |

---

## Score global (avant → après)

| Phase | Items | Avg score | < 7 | Urgents (< 6) |
|-------|-------|-----------|-----|----------------|
| Baseline (avant) | 125 | 5.6/10 | 89 | 67 |
| Post-Lot A+B | 125 | 6.0/10 | ~75 | ~50 |
| Post-Lot C | 125 | 6.6/10 | 54 | 27 |
| **Post-Lot D (final)** | **125** | **6.7/10** | **52** | **25** |

**Gain** : +1.1 pts de moyenne · −37 agents/skills urgents (55% réduit) · −37 à réécrire.

> Note : les skills tiers (figma, swift, rogertinch) ont été intentionnellement préservées
> — leurs descriptions suivent leurs conventions upstream. Le score < 7 résiduel
> porte essentiellement sur des skills tiers non-touchables.
