---
title: Intégration du /usage natif de Claude Code dans ulk
type: feature
priority: medium
status: defer
assigned: Mathieu Drouet
created: 2026-05-21
edited: 2026-06-10
reopen_when: "slash command /usage avec breakdown Skills·Subagents·MCPs·Plugins disponible dans Claude Code stable (vérifier : /usage dans le changelog CC) — re-scoper alors vers picsou (56) et gandalf (34)"
deferred: 2026-06-10
description: Consommer le breakdown /usage (Skills · Subagents · MCPs · Plugins) depuis Gandalf (34) et Picsou (56), snapshot dans 2b3 (08). Re-scopée 2026-06-10 - killbill et context-audit archivés le 2026-06-09 (killbill → picsou 56, context-audit → skill /context-audit).
---

# Intégration du `/usage` natif de Claude Code

## Contexte

Annonce de Boris Cherny (lead Claude Code) sur Threads le 2026-05-21 : la prochaine version de Claude Code embarque un slash command natif `/usage` qui retourne le breakdown des tokens consommés par **Skills · Subagents · MCPs · Plugins**, avec filtres temporels (`d` to day, `w` to week).

> CLI today, coming to Desktop next.

Exemple de sortie (issue du screenshot annonce) :

```
11% of your usage came from MCP server "testmcp"
MCP tool results stay in context for the rest of the session.
Flush them, or disable servers you don't need.

Skills              % of usage
/tmux                       8%
/babysit                    6%
/code-review                2%
/verify                     1%
/commit-push-pr             1%

Subagents           % of usage
babysit                    13%
code-review                 9%
general-purpose             6%
Explore                     2%
simplify                    1%

MCP servers         % of usage
testmcp                    11%

d to day · w to week
```

## Pourquoi c'est pertinent pour ulk

ulk a déjà tout un appareil pour traquer la santé contexte et le coût (Gandalf 34, Context Audit 55, Killbill 56, `accountability.jsonl`, `read-coverage.jsonl`, `caveman-shrink`, télémétrie CLI). **`/usage` ferme une lacune** : c'est la **seule source d'autorité native** sur la répartition réelle des tokens entre les composants Claude Code. Aujourd'hui, ulk infère ce coût indirectement (mutations dans accountability, longueur de stdout dans context-mode). `/usage` donne la mesure directe.

Le risque inverse : ulk a déjà 88 agents — il ne faut **surtout pas créer un nouvel agent** dédié à `/usage`. On consomme le signal depuis l'existant.

## Architecture cible

Quatre points d'intégration, zéro nouvel agent :

### 1. Gandalf (34) — Health check

Phase nouvelle (`phase: 3.5 — usage breakdown`) :
- Exécute `claude --print /usage` (ou équivalent stable une fois la CLI sortie).
- Parse les sections Skills/Subagents/MCPs/Plugins.
- Croise avec `accountability.jsonl` : un subagent qui consomme > 15% mais n'a produit aucune mutation = **flag `🚨 token waste`**.
- Croise avec `read-coverage.jsonl` : un skill chargé mais jamais lu = flag `dead weight`.
- Output : 1 ligne par item suspect, format `agent:pct → diagnostic → action`.

### 2. Killbill (56) — Mode `usage-killswitch`

Nouveau sous-mode (`killbill usage-killswitch`) :
- Liste les MCPs > 10% de `/usage`.
- Croise avec `framework/tools/cli-registry.json` : si une CLI native existe (règle TOK-006 déjà présente), propose la désinstallation du MCP.
- Sinon, propose le wrap via `caveman-shrink` (déjà bundlé).
- Output : recommandations chiffrées ($/mois économisés) basées sur les ratios connus (cache write 1.25× input, MCP descriptions cible -60%).

### 3. Context Audit (55) + skill `/context-audit`

Le score 0-100 actuel évalue : MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants.

Ajout d'une **5e dimension** : *concentration de l'usage*. Pénalité progressive :
- Un seul item > 25% → −10 pts.
- Un seul item > 40% → −20 pts.
- Top 3 items > 60% cumulés → −15 pts supplémentaires.

L'idée : un projet qui brûle 40% sur un seul MCP n'a pas un problème de quantité, il a un problème de **concentration** — c'est un signal faible que la masse d'outils peut sembler raisonnable tout en ayant un trou noir.

### 4. 2b3 (08) — Snapshot checkpoint

Phase 5 (ou 5.7) actuelle : memory capture. Ajout d'un snapshot `/usage` :
- Écrit `.ulk-reports/usage-<session-id>.jsonl` (1 ligne JSON normalisée par session).
- Frère du journal `read-coverage.jsonl` déjà en place.
- Permet **trend analysis cross-sessions** que le `d to day · w to week` natif ne donne pas (éphémère, session-scoped).
- Consommé plus tard par Mathieu (61) pour les métriques produit et Killbill (56) pour la corrélation coût.

## Critères d'acceptation

- [ ] `framework/tools/usage-parser.sh` créé : parse stdout `/usage` → JSON normalisé `{skills:[...], subagents:[...], mcps:[...], plugins:[...]}` ; tolérant aux changements de format (skip lignes non reconnues).
- [ ] `framework/agents/audit/34-gandalf.md` mis à jour avec phase 3.5 « usage breakdown » + règles de cross-check (accountability + read-coverage).
- [ ] `framework/agents/audit/56-killbill.md` étendu avec mode `usage-killswitch`.
- [ ] `framework/agents/audit/55-context-audit.md` + skill `~/.claude/skills/context-audit/SKILL.md` enrichis avec la 5e dimension (concentration de l'usage).
- [ ] `framework/agents/session/08-2b3.md` étendu avec phase snapshot `/usage` → `.ulk-reports/usage-<session-id>.jsonl`.
- [ ] `framework/agents/_shared/usage-integration-protocol.md` créé (référence canonique partagée par les 4 agents).
- [ ] CLAUDE.md : section « Usage Breakdown » courte renvoyant au protocole.
- [ ] Test : un dry-run sur sortie `/usage` mockée produit le bon JSON, le bon flag Gandalf, le bon score Context Audit.

## Risques et tradeoffs

1. **Format non figé** : `/usage` n'est pas encore sorti en GA. Le parser **doit** être tolérant (ignore les lignes inconnues, ne crashe jamais). Frontmatter `status: blocked` jusqu'à release stable + une semaine de stabilisation.
2. **Pas de désaveu du framework existant** : `/usage` ne remplace pas Gandalf/Killbill/Context Audit — il les **alimente**. Ne pas migrer la logique métier vers le natif.
3. **Pas de nouvel agent** : tentation de créer un agent `usage-analyst` — **refusée**. Le signal est consommé par les agents existants.
4. **Coût d'invocation** : `/usage` est probablement gratuit (lecture stats côté Claude Code), mais à vérifier. Si payant, ne l'appeler qu'en phase audit, pas à chaque session.
5. **Dépendance Desktop** : tant que `/usage` est CLI-only, l'intégration ne fonctionne que dans Claude Code CLI. Documenter cette limite dans le protocole.

## Hors scope (cartes filles potentielles)

- Dashboard agrégé multi-projets (Stark/Agathe) — à voir si les utilisateurs ulk le demandent.
- Export Linear/Notion des trends `/usage` — à évaluer dans 3 mois.
- Hook PostToolUse qui auto-déclenche `gandalf` sur dérive `/usage` — risque de bruit, à ne pas ajouter d'office.

## Liens

- Annonce source : https://www.threads.net/@boris_cherny (10 min avant 17:11 le 2026-05-21)
- Existant ulk consommé : [[../2026-04-30-OPS-ACCOUNTABILITY-V1-1/CARD]] · `framework/agents/_shared/context-hygiene-protocol.md` · `framework/agents/_shared/caveman-shrink-protocol.md`
- Agents touchés : Gandalf (34), Context Audit (55), Killbill (56), 2b3 (08), Mathieu (61) en consommateur aval
