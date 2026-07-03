---
title: Skills-radar — agent veille marketplaces & innovations community
type: feature
status: done
priority: P3
completed: 2026-05-23
assigned: Mathieu Drouet
created: 2026-05-06
edited: 2026-05-06
source: docs/research/video-skills.md (gap 2)
related: framework/agents/_shared/plugins-protocol.md, framework/community-skills/
description: Nouvel agent (66) ou routine cloud qui surveille les marketplaces (Anthropic, plugins Claude Code, GitHub topics) et produit un rapport hebdomadaire des skills/agents/plugins community pertinents pour ulk, avec verdict initial (ADOPT/SPIKE/REJECT).
---

# Skills-radar — agent veille marketplaces

## Contexte

Constat (analyse vidéo skills, 2026-05-06) : ulk pousse fort sur les agents internes (85) mais consomme peu d'innovations community récentes hors `kepano`, `figma`, `swift`, `flutter`, `addy`. Quand de bonnes skills sortent (ex: `code-review-graph` ULK-213, `humanizer` ULK-222), elles arrivent par hasard ou via spike manuel, jamais par veille structurée.

Sources actuellement non-surveillées :
- **Anthropic skills marketplace** (officiel, Claude Code)
- **GitHub topics** : `claude-code-skill`, `claude-skill`, `claude-agent`, `claude-code-plugin`
- **Plugins Claude Code marketplace** (`/plugin marketplace`)
- **Awesome lists** : `awesome-claude-code`, `awesome-claude-skills` (s'ils existent)
- **Discord/X Anthropic communauté** (out of scope automation, mais à mentionner)

> **Hypothèse Banner** : on rate 1-3 skills pertinentes par mois faute de veille. Sur 6 mois, ça représente 6-18 occasions manquées d'économie de tokens / de feature gratuite.

## Pourquoi cette tâche (P3 backlog)

| Question Banner | Réponse |
|-----------------|---------|
| **Pourquoi maintenant ?** | Pas urgent. Mais on capture la spec **maintenant** pour ne pas la perdre. |
| **Quels risques (en faisant) ?** | Coût récurrent (cloud routine) faible mais non-nul. Bruit si seuil de pertinence trop bas. |
| **Quels risques (en ne faisant pas) ?** | Décalage progressif vs écosystème. ulk devient "old guard". |
| **Impact aval ?** | Alimente le pipeline spike (ULK-XXX) et donc l'écosystème ulk. Bénéficie aussi à `tony` (audit stack) et `mathieu` (product strategy). |

## Architecture proposée

### Option A — Agent local (numéro 66)

`framework/agents/audit/66-skills-radar.md` :
- Modes : `weekly` (rapport hebdo) · `query <topic>` (ad-hoc)
- Sources via CLI : `gh search repos`, `gh api`, scraping markdown awesome-lists
- Output : `docs/skills-radar/<YYYY-MM-DD>-report.md`

Pros : simple, contrôlable, on choisit quand le lancer.
Cons : nécessite invocation manuelle.

### Option B — Routine cloud (recommandée)

Trigger cron hebdo (lundi 8h UTC) → routine Claude Code cloud → publie `docs/skills-radar/<date>.md` + ouvre une PR draft sur `main` avec la liste pour revue.

Pros : autonome, pas de friction utilisateur.
Cons : coût Anthropic récurrent (estimé : ~3K tokens/exécution × 4/mois = ~12K tokens/mois ≈ $0.10).

> Décision recommandée : **Option B** (routine cloud) — le coût est marginal et le bénéfice est régulier.

## Sources & format de veille

### Sources structurées (parsable)

| Source | Méthode | Cadence |
|--------|---------|---------|
| GitHub topic `claude-code-skill` | `gh search repos --topic=claude-code-skill --sort=updated` | Hebdo |
| GitHub topic `claude-skill` | idem | Hebdo |
| GitHub topic `claude-code-plugin` | idem | Hebdo |
| GitHub repo `anthropics/claude-skills` (s'il existe) | `gh api repos/anthropics/claude-skills/contents` | Hebdo |
| Awesome list `awesome-claude-code` | scrape README via `defuddle` | Mensuel |
| Plugin marketplace Claude Code | `/plugin marketplace list` (CLI à valider) | Hebdo |

### Filtrage initial (pré-rapport)

Pour chaque candidat, calculer un **score de pertinence ulk** 0-10 :
- ≥ 50 stars OU activité < 30 jours → +2
- License MIT/Apache → +1
- README en anglais ou français → +1
- Catégorie alignée ulk (frontend/audit/security/tokens/docs) → +3
- Pas de duplication d'un agent ulk existant → +2
- Auteur connu (kepano, addy, anthropic, ...) → +1

Seuil de mention : ≥ 6/10. En dessous : silence (sinon bruit).

### Format rapport

`docs/skills-radar/<YYYY-MM-DD>-weekly.md` :

```markdown
---
type: skills-radar-report
period: 2026-05-04 → 2026-05-11
candidates: 12
recommended_spikes: 2
---

# Skills-radar — semaine du 2026-05-04

## TOP 3 (à investiguer en priorité)

### 1. <repo> — <one-liner>
- Stars : 234 (+45 cette semaine)
- License : MIT
- Score ulk : 9/10
- Catégorie : audit / token-efficiency
- Verdict initial : **SPIKE** — créer ticket ULK-XXX
- Pourquoi : ...

## Mentions (score 6-7)
- ...

## Rejetés (avec raison courte)
- ...
```

## Critères d'acceptation

- [ ] Décision Option A vs B prise (recommandation B)
- [ ] Si Option B : routine cloud créée via `/schedule` (agent `routine` 53) avec cron hebdo
- [ ] Script `framework/tools/skills-radar-fetch.sh` qui produit le rapport
- [ ] Premier rapport généré et reviewé
- [ ] Doc `framework/agents/audit/66-skills-radar.md` (si Option A) OU `framework/managed-agents/triggers/skills-radar.ts` (si Option B)
- [ ] Hook depuis `tony (50)` : "consulter skills-radar avant recommandation stack"
- [ ] Hook depuis `mathieu (61)` : "consulter skills-radar pour signaux d'innovation"

## Estimation effort

- Spec affinée : 1h
- Script fetch + scoring : 3h
- Routine cloud setup : 1h
- Premier rapport + tuning seuil : 1h
- Doc + intégrations agents : 1h

**Total : 6-7h** — à plotter sur 1 sprint dédié.

## Dépendances

- `gh` CLI (déjà required)
- `defuddle` CLI (déjà required, pour scraping awesome-lists)
- Routine cloud Anthropic (si Option B) — déjà disponible via agent `routine` (53)

## Notes Banner

> Cette feature est **P3 par construction**. Elle ne débloque rien de critique. Elle prévient une dérive lente (rater des innovations community). Donc : la garder en backlog, la ressortir quand on aura un sprint "polish & infra" plutôt que de la pousser au-dessus de tâches produit. Mais la spec doit exister pour qu'on puisse la sortir vite quand le moment vient.

## Changelog

- 2026-05-06 · bruce · création spec backlog depuis gap analyse vidéo skills
