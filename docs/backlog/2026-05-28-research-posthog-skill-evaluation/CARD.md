---
title: "research(skills): évaluer npx skills add PostHog/posthog pour les agents ulk"
type: research
status: done
priority: medium
created: 2026-05-28
edited: 2026-06-04
completed: 2026-05-28
source: demande utilisateur 2026-05-28 — "ajoute PostHog/posthog dans les agents où c'est pertinent"
---

# research(skills): évaluer `npx skills add PostHog/posthog` pour les agents ulk

## Contexte

Demande : intégrer la/les skill(s) de `PostHog/posthog` dans les agents ulk où c'est pertinent.
Hypothèse implicite probable : PostHog = analytics produit → pertinent pour **obiwan (61)** (CPO, métriques produit, déjà mention "analytics Amplitude/PostHog/GA"), éventuellement **frodo (62)**, **marketing-maestro (36)**.

## Constat (recherche 2026-05-28)

Le dépôt `PostHog/posthog` expose ses skills sous `.agents/skills/**/SKILL.md` (+ `products/*/skills/`).
**Ce sont des skills internes au développement du monorepo PostHog**, pas des skills d'intégration analytics dans une app tierce. Échantillon :

| Skill | Rôle réel |
|-------|-----------|
| `run-posthog` | Lancer la stack dev PostHog (Django + Vite + Celery + ClickHouse + Kafka…) |
| `clickhouse-migrations` · `django-migrations` | Migrations internes PostHog |
| `writing-kea-logics` · `using-kea-disposables` | State management interne (Kea) |
| `implementing-mcp-tools` · `implementing-mcp-ui-apps` | Dév des MCP PostHog |
| `react-doctor` · `setup-web-tests` · `playwright-test` | Tooling frontend PostHog |
| `writing-skills` | Authoring de skills **PostHog** |
| `security-audit` | Audit sécu (générique-ish, mais calibré PostHog) |
| `qa-team` | Revue multi-agents de diff (générique-ish) |

**Aucune** skill « ajouter le tracking / feature flags / session replay PostHog à VOTRE produit » — l'usage attendu pour obiwan/CPO.

## Verdict de pertinence

| Cible envisagée | Pertinent ? | Raison |
|-----------------|-------------|--------|
| obiwan (61) — analytics produit | ❌ Non | Skills = dév de PostHog, pas intégration analytics |
| frodo (62) / marketing (36) | ❌ Non | idem |
| ed209 (52) | ⚠️ Marginal | `security-audit` redonde avec l'audit OWASP 10 axes existant |
| harper (66) / gstack `/qa` | ⚠️ Marginal | `qa-team` redonde avec la revue adversariale existante |

→ **Recommandation : ne PAS câbler `PostHog/posthog` dans les agents.** Le repo n'apporte rien que ulk ne couvre déjà, et son cœur (skills dev-interne PostHog) est hors périmètre.

## Alternatives si le besoin réel est « PostHog analytics produit »

- **MCP PostHog officiel** (`mcp.posthog.com`) — requêtes analytics, feature flags, insights depuis un agent. À câbler éventuellement dans obiwan (61) mode `audit`/`advise`.
- **Docs posthog-js / posthog-python** via `curl.md` à la demande (pas besoin de skill vendorée).
- Skill d'intégration dédiée si une bonne source communautaire existe (à sourcer via skills-radar 70).

## Tasks

- [x] Lister les SKILL.md de `PostHog/posthog` et qualifier leur nature ✓ 2026-05-28
- [x] Évaluer la pertinence par agent ✓ 2026-05-28
- [x] **DÉCISION UTILISATEUR (2026-05-28)** : (a) **ne rien câbler** — retenu. `PostHog/posthog` n'apporte rien que ulk ne couvre déjà ; ses skills sont du dév-interne PostHog (hors périmètre).
- [~] ~~Si (b) ou (c) : implémenter~~ **NON-APPLICABLE** — option (a) retenue, aucun agent ni skills-sources.json modifié.

## Résolution

Aucun câblage. La piste « PostHog analytics produit » (MCP officiel dans obiwan 61) reste **ouverte** si le besoin se confirme un jour — la rouvrir via une nouvelle carte, ne pas réévaluer `PostHog/posthog` (verdict figé : repo de dév-interne).

## Requirements

- Ne pas introduire de skill redondante avec un agent ulk existant sans justification explicite
- Si câblage MCP : suivre `_shared/cli-tools-protocol.md` (CLI > MCP, fallback documenté)
- Toute entrée registry doit avoir slug/repo/skill/type/description/license + passer la régénération credits
