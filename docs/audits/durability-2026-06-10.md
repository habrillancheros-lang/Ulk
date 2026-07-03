---
title: Durability audit — ulk roster (run #3 — Claude Fable 5 trigger)
type: audit
date: 2026-06-10
kata: 2026-06-05-kata-agent-durability-audit
rubric: "framework/agents/_shared/model-policy.md § Durabilité — amplificateur vs compensateur"
prior_run: docs/audits/durability-2026-06-09.md
trigger: "model-release — Claude Fable 5 (claude-fable-5, tier Mythos au-dessus d'Opus)"
agents_audited: 77
---

# Durability audit — run #3 (Claude Fable 5)

**Trigger :** sortie de Claude Fable 5 (`claude-fable-5`, 2026-06-09) — nouveau tier **au-dessus** d'Opus, 2× le prix ($10/$50 MTok), contexte 1M, sortie 128K.

**Méthode :** delta-only depuis le run #2 (2026-06-09, trigger Claude 4.x). Les amplifiers KEEP non contestés ne sont pas relus.

---

## Fait structurant : Fable 5 ne change PAS le runtime par défaut

L'alias `opus` continue de résoudre vers `claude-opus-4-8` — **aucun des 77 agents ne bascule de modèle**. Fable 5 est session-only (`/model fable`), opt-in et 2× plus cher. Conséquence : les conditions d'invalidation liées à « un modèle par défaut plus capable » ne sont **pas déclenchées** par cet événement.

Second fait : le **sens du coût s'inverse**. Les runs précédents érodaient les compensateurs token-economy via « les tokens deviennent moins chers ». En session fable, les tokens sont 2× **plus** chers — les compensateurs d'économie (discipline de budget gandalf, shell pre-digest godspeed) y gagnent de la valeur au lieu d'en perdre.

---

## Delta roster depuis run #2

| Type | Détail |
|------|--------|
| Archivage 2026-06-09 | **21 agents** → `_archived/` (epic consolidation-maturité v7) — dont **5 des 6 WATCH** du run #2 : friday (09), claude-md-optimizer (42), tools-checker (43), context-audit (55), code-graph (63) — et **1 des 2 SUNSET-CANDIDATES** : code-graph (63) |
| Fusions | picsou (56) = ex-killbill + ex-picsou (26) · benjamin (64) absorbe rodin (46) |
| Population auditée | 98 → **77** (74 amplifier / 2 mixed / 1 compensatory) |

> L'archivage a résolu hors-kata la majorité de la dette compensatoire suivie : la file WATCH passe de 6 à 2.

---

## Réévaluation des 3 non-amplifiers

### gandalf (34) — compensatory · SUNSET-CANDIDATE

**Condition d'invalidation :** context ≥ 2M + native context-budget management.

**État à Fable 5 :** contexte 1M — **sous le seuil de 2M**, et uniquement en session fable opt-in. La politique ulk désactive en plus le 1M par défaut (`CLAUDE_CODE_DISABLE_1M_CONTEXT=1`, `--with-session-defaults`). Pas de native budget management annoncé. En session fable, la discipline de budget devient même **plus** rentable (tokens 2×).

**Verdict : SUNSET-CANDIDATE (inchangé) — érosion en pause, tilt coût inversé en session fable.**

### godspeed (00) — mixed · WATCH

Le cœur durable (classification d'état projet) serait amplifié par Fable 5, mais godspeed tourne sur **haiku** — non concerné par l'événement. Le shell compensatoire (cache/pre-digest) gagne de la valeur quand l'orchestrateur appelant tourne en fable (tokens évités 2× plus chers). Le seuil de reclassification du run #2 (shell < 20% de la valeur) n'est pas approché.

**Verdict : WATCH (inchangé).**

### xavier (57) — mixed · WATCH

Même dynamique que run #2 : le shell (garde contre la confusion d'identité projet) s'éroderait si le modèle **par défaut** progressait — il n'a pas changé. Le cœur (confirm gate destructif) reste indépendant de l'IQ modèle.

**Verdict : WATCH (inchangé).**

---

## Effet Fable 5 sur les amplifiers

Aucune relecture individuelle nécessaire : les 74 amplifiers gagnent par définition quand un tier supérieur devient accessible (`/model fable` les rend plus capables sans modification). Deux candidats à attribution frontmatter identifiés dans `model-policy.md` § fable : **thor (74)** et **loki (75)** — décision conditionnée à un bench coût/gain (run identique opus vs fable), **différée** faute de mesure. Voir `docs/backlog/2026-06-10-task-fable-5-agent-audit/CARD.md` étape 5.

---

## Verdict final

| Verdict | Agents | Action |
|---------|--------|--------|
| SUNSET-NOW | 0 | — |
| SUNSET-CANDIDATE | gandalf (34) | Surveiller : context ≥ 2M **par défaut** + native budget mgmt |
| WATCH | godspeed (00), xavier (57) | Réévaluer au prochain bump du modèle **par défaut** |
| KEEP | 74 amplifiers | — |

**Aucun retrait proposé.** Roster à 96% amplifiers (74/77) — le plus sain des trois runs, principalement grâce à l'archivage du 2026-06-09.

**Prochains triggers :**

| Événement | Impact |
|-----------|--------|
| `opus` rebascule vers un tier Fable-class (ou prix fable ÷ 2) | re-run complet — l'érosion des shells godspeed/xavier reprend |
| Context ≥ 2M par défaut + native budget management | gandalf (34) → SUNSET-NOW |
| Bench thor/loki opus vs fable disponible | décision `model: fable` frontmatter |
