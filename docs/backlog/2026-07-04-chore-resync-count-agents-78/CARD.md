---
title: Resync du count d'agents 77→78 — résidus vivants ambigus
type: spec
status: done
assigned: Mathieu Drouet
created: 2026-07-04
edited: 2026-07-04
description: "Traiter les occurrences "77 agents" vivantes restantes qui exigent un arbitrage (ventilation durabilité, numérotation) et non un simple remplacement de count, suite au fix #221."
---

# Resync du count d'agents 77→78 — résidus vivants ambigus

## Contexte

Le registry contient **78 agents** depuis `43c4d58`. Le fix #221 (commit
`6b5afe05`) a resynchronisé la surface publique (`releases-index.html`) et le
roster vivant de bruce (`25-bruce.md` + `registry.json`/`.md` +
`commands/bruce.md`) de 77 vers 78. Le résidu net `behavioral-eval-protocol.md:97`
a été corrigé dans le même sillage.

Restent des occurrences **"77" qui ne sont PAS de simples counts de roster** et
demandent un arbitrage éditorial — d'où cette carte plutôt qu'un `sed`.

## Résidus à traiter (avec le piège de chacun)

### 1. Ventilation durabilité — `77` = agents *classés*, pas roster total

- `framework/agents/_shared/model-policy.md:220` — `### Distribution (85 entrées — 77 agents + 8 skills ulk)`
- `framework/agents/_shared/model-policy.md:222` — `Le roster actuel est de 77 agents (74 amplificateurs / 2 mixed / 1 compensateur)`
- `CLAUDE.md` (racine) § Durabilité + § Agent System — `74 amplificateurs / 2 mixed / 1 compensateur (77 agents)`

> ⚠️ **Piège** : `74 + 2 + 1 = 77`. Ce "77" est le nombre d'agents **audités en
> durabilité** (kata `2026-06-05`), pas le count du roster. Le 78ᵉ agent (**vinci
> 80**, ajouté après l'audit) n'est **pas encore classé**. Passer à "78" en gardant
> `74/2/1` casserait l'arithmétique.

**Fix correct** = rejouer l'audit de durabilité pour classer vinci (80), puis
mettre à jour la ventilation (ex. `75/2/1` ou `74/3/1` selon le verdict) ET les
counts "77→78" en une seule passe cohérente. Réf : kata
`2026-06-05-kata-agent-durability-audit`.

### 2. Numérotation — `prochain #77` est stale vs `80`

- `CLAUDE.md` (racine) § Agent System — `Pivot agents (prochain #: **77**)`

> ⚠️ Distinct du count. Selon `.claude/rules/agents-authoring.md` : *« Plage v7+ :
> 80–99, premier libre = 80. Les IDs 77–79 sont un buffer non alloué. »* Donc
> "prochain #77" devrait être **80**. Bug de numérotation indépendant du count.

## Occurrences à NE PAS toucher (historique daté)

`CHANGELOG.md`, `docs/audits/sargeras-*.md`, `docs/audits/durability-*.md`,
`docs/research/*` — ces "77 agents" décrivent l'état du roster à un instant
daté ; les réécrire falsifierait le journal.

## Résolution (2026-07-04)

**La prémisse « vinci non classé » était fausse.** La vérité terrain du registry
(`jq '.agents[].durability'`) donne **75 amplifier / 2 mixed / 1 compensatory = 78** :
vinci (80) porte déjà `durability: amplifier` dans son frontmatter. L'audit
n'avait donc pas à être rejoué — seule la **prose dérivée** (model-policy, CLAUDE.md)
était en retard sur le source. Réaligner suffisait.

**Écart sur la numérotation** : la carte visait `prochain #: 77 → 80`, mais vinci
**occupe déjà #80**. Le vrai prochain libre est **81** (77–79 = buffer, 80 = vinci).
`agents-authoring.md:123` portait le même bug (« premier libre = 80 ») → corrigé
lui aussi.

**Note durable** : ces counts sont de la prose écrite à la main dérivée du registry
→ ils re-dériveront. Fix pérenne éventuel = générer le count/la ventilation depuis
`registry.json` plutôt que les maintenir en dur (backlog séparé si souhaité).

## Definition of Done

- [x] ~~Audit durabilité rejoué~~ → **déjà à jour dans le source** : vinci = amplifier (75/2/1=78)
- [x] `model-policy.md` §220 (86 entrées — 78 agents + 8 skills) / §222 (75/2/1, 78) cohérents
- [x] `CLAUDE.md` § Durabilité (75/2/1, 78 agents) + § site vitrine (78 fiches) à jour
- [x] `CLAUDE.md` numérotation `prochain #: 77` → **81** (pas 80 : vinci occupe 80) + `agents-authoring.md:123`
- [x] `generate-registry.cjs` = no-op (aucun frontmatter touché) + golden 552/552 verts
- [x] Historique préservé : `CHANGELOG`, `docs/audits/*`, `model-policy.md:78` (chantier daté 2026-06-10)