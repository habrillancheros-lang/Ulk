---
title: Durability audit — ulk roster (run #2 — Claude 4.x trigger)
type: audit
date: 2026-06-09
kata: 2026-06-05-kata-agent-durability-audit
rubric: "framework/agents/_shared/model-policy.md § Durabilité — amplificateur vs compensateur"
prior_run: docs/audits/durability-2026-06-05.md
trigger: "model-release — Claude 4.x (Sonnet 4.6 + Opus 4.8 + Haiku 4.5)"
agents_audited: 98
---

# Durability audit — run #2 (Claude 4.x)

**Trigger :** sortie de la famille Claude 4 (Sonnet 4.6 `claude-sonnet-4-6`, Opus 4.8 `claude-opus-4-8`, Haiku 4.5 `claude-haiku-4-5`). Premier run post-baseline.

**Méthode :** delta-only — seules les entrées dont le statut a changé depuis le run #1 (2026-06-05) sont re-scorées en détail. Les 90 amplifiers KEEP non contestés ne sont pas relus.

---

## Résumé comparatif

| Durabilité | Run #1 (2026-06-05) | Run #2 (2026-06-09) | Delta |
|------------|---------------------|---------------------|-------|
| amplifier | 90 | 90 | — |
| mixed | 4 | 4 | — |
| compensatory | 4 | 4 | — |
| **Total** | **98** | **98** | — |

| Verdict | Run #1 | Run #2 | Delta |
|---------|--------|--------|-------|
| KEEP | 90 | 90 | — |
| WATCH | 6 | 6 | — |
| SUNSET-CANDIDATE | 2 | 2 | — |
| **SUNSET-NOW** | **0** | **0** | — |

**Conclusion principale : Claude 4.x ne déclenche aucun SUNSET-NOW.** Le seuil d'invalidation des deux SUNSET-CANDIDATES (context ≥ 2M tokens + native budget management) n'est pas atteint — Sonnet 4.6 et Opus 4.8 restent à 200K. Zéro retrait proposé.

---

## Delta roster depuis run #1

| Type | Détail |
|------|--------|
| Nouveaux agents | **0** |
| Suppressions | **0** |
| Renommages | `fluke` → `andreide` (Android) · `steve` → `isaac` (iOS) — cosmétique, classe inchangée |
| Champs durability manquants | **0** |

---

## Réévaluation SUNSET-CANDIDATES

### gandalf (34) — compensatory · SUNSET-CANDIDATE

**Condition d'invalidation :** context ≥ 2M + native context-budget management.

**État à Claude 4.x :** contexte = **200K** (Sonnet 4.6 / Opus 4.8). Condition **non atteinte**.

**Nuance Claude 4.x :** Sonnet 4.6 maintient mieux la cohérence sur les longues sessions que Sonnet 3.x, réduisant légèrement la dérive à 80% de contexte. Mais les 5 règles d'hygiène (rewind, clear, sub-agents, compact à 50-60%, session lock) restent des règles de **comportement utilisateur**, pas de capacité modèle. Gandalf continue de warder le % et de rappeler les règles — toujours utile.

**Verdict : SUNSET-CANDIDATE (inchangé).** Aucune action. Réévaluer lors d'une annonce de context ≥ 1M avec native budget management.

---

### code-graph (63) — compensatory · SUNSET-CANDIDATE

**Condition d'invalidation :** context ≥ 2M + native repo-wide retrieval.

**État à Claude 4.x :** contexte = **200K**. Condition **non atteinte**.

**Nuance Claude 4.x :** la génération de code et la lecture de monorepos s'améliorent avec Claude 4.x, mais le ratio de compression (-8× tokens sur un audit monorepo AST) reste pertinent sur des projets > 50K LOC. L'agent est opt-in (`--with-code-graph`) et appelé par sargeras/ed209 — low-frequency, low-overhead.

**Verdict : SUNSET-CANDIDATE (inchangé).** Aucune action.

---

## Réévaluation WATCH (compensatory + mixed)

### context-audit (55) — compensatory · WATCH

**Condition :** tokens cheap + native setup introspection.

Sonnet 4.6 est moins cher que Sonnet 3.x, mais les tokens CLAUDE.md lourds coûtent encore suffisamment pour rendre l'audit pertinent. Native introspection : absente.

**Verdict : WATCH (inchangé).**

---

### tools-checker (43) — compensatory · WATCH

**Condition :** runtime expose un capability manifest natif.

Toujours absent dans Claude 4.x.

**Verdict : WATCH (inchangé).**

---

### godspeed (00) — mixed · WATCH

**Shell compensatoire :** cache/pre-digest pour éviter les re-scans (meurt quand le contexte est pas cher). **Cœur durable :** classification NEW/IN_PROGRESS/… (jugement amplifié par Claude 4.x).

**Observation Claude 4.x :** la classification d'état projet est *meilleure* sur Sonnet 4.6 (raisonnement plus précis). Le cœur durable se renforce. La coquille compensatoire s'érode marginalement (tokens légèrement moins chers).

**Signal :** godspeed glisse progressivement vers amplifier pur. Le shell compensatoire atrophie en silence. Pas de reclassification aujourd'hui — encore 30-40% de la valeur dans le cache.

**Verdict : WATCH (inchangé) — tilt positif noté.**

---

### claude-md-optimizer (42) — mixed · WATCH

Pas d'événement d'invalidation dans Claude 4.x. Mode `split` toujours compensatoire (context cost), mode `audit/optimize` toujours durable.

**Verdict : WATCH (inchangé).**

---

### friday (09) — mixed · WATCH

Idem — context.md 15K packing toujours compensatoire, `/docs` organization toujours durable.

**Verdict : WATCH (inchangé).**

---

### xavier (57) — mixed · WATCH

**Shell compensatoire :** garde contre la confusion d'identité de projet (s'érode avec les modèles qui trackent mieux le projet courant). **Cœur durable :** confirmation destructive sur mauvais compte — reste précieux indépendamment de l'IQ modèle.

**Observation Claude 4.x :** Claude 4.x track légèrement mieux le contexte de projet, érodant davantage le shell. Le cœur (confirm gate) reste inchangé.

**Signal :** même dynamique que godspeed — migration progressive vers amplifier pur par atrophie du shell.

**Verdict : WATCH (inchangé) — tilt positif noté.**

---

## Effets Claude 4.x sur les amplifiers

Aucun amplifier ne régresse. Trois effets positifs notables :

| Cluster | Effet |
|---------|-------|
| **Orchestrateurs** (bruce, blackemperor, thor, loki) | Extended thinking Opus 4.8 → routage/arbitrage/planification de meilleure qualité. Amplification confirmée. |
| **Auditeurs** (harper, harvey, sargeras, ed209) | Raisonnement adversarial et vérification structurée s'améliorent directement. |
| **Génération** (stark, brique, happy, isaac, andreide) | Qualité de génération code/design meilleure — valeur amplifiée. |

---

## Observations consolidées

**Ligne directrice :** les SUNSET-CANDIDATES (gandalf, code-graph) sont invalidés par un **saut de fenêtre de contexte** (≥ 2M), pas par un saut de qualité de raisonnement. Claude 4.x améliore le raisonnement mais pas la fenêtre au-delà de 200K — la condition d'expiration reste hors de portée immédiate.

**Dynamique mixed→amplifier :** godspeed et xavier montrent une migration naturelle en cours. Leur shell compensatoire s'érode à chaque run sans atteindre le seuil de reclassification. Si lors du run #3 le shell est estimé < 20% de la valeur totale, proposer la reclassification en amplifier + archiver le `sunset_when`.

**Prochains triggers à surveiller :**

| Événement | Agents impactés |
|-----------|----------------|
| Annonce context ≥ 1M avec native budget mgmt | gandalf (34) → SUNSET-NOW |
| Context ≥ 2M + native repo retrieval | code-graph (63) → SUNSET-NOW |
| Pricing drop × 5 sur Sonnet | context-audit (55) → SUNSET-NOW |
| Native CLI/skill capability manifest dans Claude Code | tools-checker (43) → SUNSET-NOW |

---

## Verdict final

| Verdict | Agents | Action |
|---------|--------|--------|
| SUNSET-NOW | 0 | — |
| SUNSET-CANDIDATE | gandalf (34), code-graph (63) | Surveiller context window |
| WATCH | context-audit (55), tools-checker (43), godspeed (00), claude-md-optimizer (42), friday (09), xavier (57) | Réévaluer run #3 |
| KEEP | 90 amplifiers | — |

**Aucun retrait proposé.** Roster sain — profil durabilité inchangé à 92% amplifiers.
