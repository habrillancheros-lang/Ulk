# Doc Flow Protocol — ULK-DF1

> Spec du **flux documentaire continu** : capture en temps réel des événements de session, compaction quotidienne en pages wiki, mise en forme/état de la doc projet. Pilier de la promesse "doc qui s'écrit au fur et à mesure".

---

## Pourquoi

Trois douleurs récurrentes :

1. **La doc post-hoc est toujours en retard** : on documente après, on oublie le pourquoi
2. **La doc tombe en jachère** : frontmatter vieillissant, wikilinks cassés, doublons accumulés
3. **Les commits hors-ulk** (Claude Code mobile, dictée, IDE manuel) ne sont jamais documentés

Solution : un trio d'agents complémentaires — `chronicler` capture en continu, `doc-mason` remet en forme, `godspeed` (phase 1.6) signale les commits à rattraper.

---

## Les 3 acteurs

### `chronicler` (63) — agent docs/

**Rôle** : la doc qui s'écrit au fur et à mesure.

| Quoi | Comment |
|------|---------|
| Capture continue | Hook PostToolUse → `docs/_chronicle/<YYYY-MM-DD>.md` (append-only, append d'événements) |
| Compaction quotidienne | À la demande ou en fin de session : transforme le journal du jour en pages wiki structurées dans `docs/_chronicle/wiki/` |
| Index | `docs/_chronicle/INDEX.md` listing par date + tags |
| Format | Markdown + frontmatter Obsidian-compatible (graph view fonctionnel) |

Triggers d'invocation :
- `/ulk:chronicle` (digest manuel)
- `/ulk:chronicle status` (état du chronicle)
- `/ulk:chronicle pause` / `resume` (toggle hook)
- Auto-invocation par 2b3 phase 5 (checkpoint quotidien)

### `doc-mason` (64) — agent docs/

**Rôle** : remet la doc en forme et en état.

| Mode | Action | Écriture |
|------|--------|----------|
| `audit` | Inventaire des problèmes (frontmatter manquant, wikilinks morts, doublons, orphelins) | Rapport seul |
| `fix` | Corrections sécuritaires (frontmatter normalisé, archive des obsolètes vers `docs/_attic/`) | Oui |
| `deep` | LLM-assisté : détection contradictions inter-pages, fusion de doublons sémantiques | Oui (avec confirmation) |

Triggers d'invocation :
- `/ulk:doc-mason` ou `/ulk:doc-mason audit` (par défaut)
- `/ulk:doc-mason fix`
- `/ulk:doc-mason deep`
- Auto en checkpoint 2b3 (mode `audit` seul, jamais `fix` sans demande explicite)
- Routé par Bruce après Godspeed phase 1.6 si commits externes détectés

### `godspeed` (00) phase 1.6 — détection upstream

Voir `framework/agents/session/00-godspeed.md` §Phase 1.6.

Détecte les commits faits hors ulk. **Ne route pas** — Bruce décide ensuite d'invoquer `doc-mason` (documenter les fichiers touchés) et/ou `chronicler` (archiver l'événement comme source).

---

## Frontière avec lovecraft (47) / Knowledge Vault Loop

Le risque : `chronicler` et `lovecraft memory` se chevauchent. Distinction explicite :

| | lovecraft (47) | chronicler (63) |
|--|---------------|-----------------|
| **Quoi** | Mémoire **structurée** par catégories | Flux **continu** d'événements |
| **Granularité** | Décisions, leçons, conventions | Edits, commits, invocations d'agent |
| **Cycle** | Manuel (`memory capture`) ou checkpoint 2b3 | Continu (PostToolUse) + digest quotidien |
| **Surface** | `docs/_memory/<category>/` + bloc CLAUDE.md | `docs/_chronicle/<date>.md` + `docs/_chronicle/wiki/` |
| **Lecture** | `lovecraft memory surface` (godspeed 1.5) | `chronicle status` ou exploration manuelle |

**En pratique** : chronicler **alimente** lovecraft. À chaque digest quotidien, chronicler peut remonter les événements significatifs vers `lovecraft memory capture` (mais pas l'inverse). Les deux co-existent.

---

## Format des artefacts

### `docs/_chronicle/<YYYY-MM-DD>.md` (journal brut, append-only)

```markdown
---
date: 2026-04-28
session: <slug>
events_count: 47
---

## 14:32 — Edit framework/agents/docs/63-chronicler.md
- 12 lignes ajoutées, 0 supprimées
- Contexte : implémentation chronicler

## 14:35 — Bash: git commit
- "feat(doc-flow): add chronicler agent"
- sha: <abbrev>

## 14:40 — Read framework/agents/_shared/memory-protocol.md
- Pour borne avec lovecraft
```

### `docs/_chronicle/wiki/<YYYY-MM-DD>-<topic>.md` (page compactée)

```markdown
---
date: 2026-04-28
type: synthesis
sources:
  - "[[2026-04-28#14:32]]"
  - "[[2026-04-28#14:35]]"
tags: [doc-flow, agent-creation]
---

# Implémentation chronicler

Décision : agent docs/63 dédié à la capture continue, frontière nette avec lovecraft (mémoire structurée).
…
```

### `docs/_chronicle/INDEX.md` (index)

Liste des journaux + pages wiki, avec wikilinks Obsidian.

### `docs/_attic/` (archives doc-mason)

Pages obsolètes archivées par doc-mason en mode `fix`. Préserve l'historique (jamais de suppression).

---

## Hook PostToolUse (chronicler)

Spec du hook `chronicle.sh` (livré séparément, opt-in via `./install.sh --with-chronicle`) :

- Déclenchement : PostToolUse sur `Edit`, `Write`, `MultiEdit`, `Bash` (commits), `Task`
- Durée : < 50 ms (sinon le hook timeout)
- Sortie : 1 ligne append à `docs/_chronicle/<date>.md`
- Pas d'appel LLM en hook (sinon coûts qui explosent)
- Désactivable par fichier `.chronicle-pause` à la racine

---

## Acceptance criteria

1. **Capture** : 50 événements appendés en 1 journée, journal lisible dans Obsidian (graph view OK)
2. **Compaction** : `/ulk:chronicle` produit ≤ 5 pages wiki par jour, chacune avec frontmatter complet et wikilinks vers les événements sources
3. **Audit doc-mason** : sur un repo avec frontmatter incohérent, retourne un rapport listant ≥ 3 catégories d'issues
4. **Fix doc-mason** : préserve toute la doc (rien dans `_attic/` ne disparaît, archives uniquement)
5. **Pas de doublon** avec lovecraft : chronicler ne touche pas `docs/_memory/`
6. **Routing Godspeed → Bruce → doc-mason** : un commit "external" détecté en 1.6 déclenche bien le routing dans Bruce phase 0.6

---

## Roll-out

| Phase | Livrable |
|-------|----------|
| **Phase 1 (cette PR)** | Agents `chronicler` + `doc-mason` (markdown) + ce protocole |
| **Phase 2** | Hook `chronicle.sh` opt-in via `./install.sh --with-chronicle` |
| **Phase 3** | Bruce phase 0.6 : intégration Godspeed 1.6 → routing doc-mason/chronicler |
| **Phase 4** | Skills `~/.claude/skills/chronicle/` et `~/.claude/skills/doc-mason/` |

---

## Liens avec autres protocoles

- `_shared/memory-protocol.md` — frontière lovecraft (mémoire structurée vs flux continu)
- `_shared/context-manifest-protocol.md` — chronicler et doc-mason déclarent leur budget
- `_shared/update-protocol.md` — doc-mason hérite des règles de mise à jour incrémentale
- `agents/session/00-godspeed.md` §Phase 1.6 — détection upstream des commits hors-ulk

---

*Spec ULK-DF1 — flux documentaire continu, complémentaire au Knowledge Vault Loop.*
