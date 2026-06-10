---
title: /ulk:handoff — snapshot session→session lisible
type: feature
status: done
priority: medium
assigned: Mathieu Drouet
created: 2026-05-20
edited: 2026-06-04
source: docs/research/spectre-vs-ulk-2026-05-20.md (axe #1 de l'analyse Spectre)
related:
  - framework/agents/session/08-2b3.md
  - framework/agents/session/47-lovecraft.md
  - framework/agents/_shared/memory-protocol.md
  - framework/agents/_shared/context-hygiene-protocol.md
inspired_by: Codename-Inc/spectre — commande /spectre:handoff
description: Nouvelle commande /ulk:handoff (agent 66 ou skill bundlée) qui produit un snapshot court et lisible de l'état de la session courante (branche, carte active, fichiers chauds, décisions ouvertes, prochain pas, pistes abandonnées), destiné à être lu en premier par la session suivante. Complète 2b3 (checkpoint git) et lovecraft (mémoire long-terme) sur la dimension manquante : la continuité immédiate session→session.
---

# /ulk:handoff — snapshot session→session

## Contexte

Spectre (Codename-Inc) érige `/spectre:handoff` en commande pivot : un document court mis à jour à chaque fin de session, qui décrit *où on en est* — pas la mémoire long-terme, pas l'historique git, mais l'état mental immédiat.

Ulk a :
- **2b3 (08)** — checkpoint git + résumé phase (orienté commit/qualité, pas continuité humaine)
- **lovecraft (47)** — mémoire long-terme cross-projet (`docs/_memory/`, patterns durables)
- **CLAUDE.md** — règles projet stables

Manque le **maillon court terme** : *« je reprends la session — qu'est-ce qui était en cours hier soir ? »*. Aujourd'hui la réponse vient de `git log`, des notes mentales, ou d'un re-onboarding partiel coûteux en tokens.

> **Hypothèse Banner** : sur une session reprise après 24h+, le re-onboarding coûte 5-15K tokens (relire la dernière conversation, ré-explorer le code, redécouvrir l'état). Un HANDOFF.md de 200 lignes lu en démarrage économise ~80% de ce coût.

## Pourquoi maintenant

| Question Banner | Réponse |
|-----------------|---------|
| **Pourquoi maintenant ?** | Effort faible (~4h), gain immédiat sur toute session reprise. Pas de prérequis. |
| **Risques (en faisant) ?** | Un fichier de plus à maintenir. Si pas lu en démarrage → mort. Mitigation : auto-load via godspeed Phase 0. |
| **Risques (en ne faisant pas) ?** | Re-onboarding coûteux sur sessions longues / reprises. Dérive contexte sur tâches multi-sessions. |
| **Impact aval ?** | Alimente godspeed (00) au démarrage. Réduit la charge sur lovecraft surface. Améliore expérience `/clear` (handoff écrit avant clear → continuité). |

## Architecture

### Forme

Choix : **slash command + skill bundlée**, pas un nouvel agent numéroté.

Raisons :
- Action simple, déterministe, pas de jugement complexe → pas besoin d'un agent dédié.
- Skill = invocable depuis n'importe quel agent (2b3 peut l'appeler à la Phase 5, gandalf peut le suggérer à 50% contexte).
- Réserve le numéro 66 pour test-architect (axe #5 de l'analyse Spectre).

### Fichier produit

`docs/_handoff/HANDOFF.md` (single file, overwrite à chaque handoff — pas d'historique, le dernier suffit).

Format :

```markdown
---
date: 2026-05-20T18:42:00+02:00
session_id: <short-hash>
agent: handoff
branch: feat/auto-skill-gen
mode: faru
---

# Handoff — 2026-05-20 18:42

## État courant
- **Branche** : feat/auto-skill-gen
- **Carte active** : docs/backlog/2026-05-20-FEATURE-AUTO-SKILL-GEN/CARD.md
- **Dernier commit** : a1b2c3d "feat(dream): scaffold pattern detector"
- **Tests** : ✅ unit · ⚠️ integration (1 flaky)

## En cours
- Détecteur de patterns dans `framework/agents/_shared/auto-dream-protocol.md` (D6.5)
- Bloqué sur : choix du format SKILL.md auto-généré (frontmatter `auto: true` ou champ séparé ?)

## Décisions ouvertes
- Seuil de promotion : N=3 occurrences vs N=5 (à trancher avec mathieu 61)
- Sandbox : autoriser écriture dans `~/.claude/skills/auto-*/` uniquement ?

## Fichiers chauds
- framework/agents/_shared/auto-dream-protocol.md:142 — ajout phase D6.5
- framework/tools/hooks/auto-dream.sh:88 — branche promotion à câbler
- ~/.claude/skills/auto-tailwind-v4/SKILL.md — exemple généré à vérifier

## Prochain pas
1. Décider seuil N (lancer benchmark sur memory existante)
2. Écrire D6.5 dans le protocole
3. Câbler le hook (5 lignes)

## À éviter / pistes abandonnées
- Approche A : tout faire dans lovecraft.md — trop couplé, abandonné 17h.
- Approche B : agent dédié 67-skill-gen — overkill, fusionné dans dream.
```

### Invocation

```bash
/ulk:handoff                          # génère HANDOFF.md depuis l'état courant
/ulk:handoff --quick                  # version courte (état + prochain pas seulement)
/ulk:handoff --read                   # affiche HANDOFF.md s'il existe (lecture seule)
```

Auto-déclenchement (opt-in via `./install.sh --with-handoff-hook`) :
- Hook `Stop` (avant fin de session Claude Code) → génère HANDOFF.md
- Hook `SessionStart` → si HANDOFF.md < 7j, l'injecte en contexte de démarrage

### Intégration avec l'existant

| Agent | Phase | Comportement |
|-------|-------|--------------|
| **godspeed (00)** | Phase 0 (pre-diagnostic) | Lit HANDOFF.md s'il existe < 7j et l'expose à Bruce |
| **2b3 (08)** | Phase 5.8 (post-commit, fin checkpoint) | Appelle `/ulk:handoff` automatiquement |
| **gandalf (34)** | Sur signal contexte > 60% | Suggère `/ulk:handoff` avant `/compact` proactif |
| **lovecraft (47)** | `memory capture` | Ne touche **pas** HANDOFF.md (scope distinct : court terme vs long terme) |

### Pas de chevauchement avec MEMORY.md

| Fichier | Scope | Durée de vie | Format |
|---------|-------|--------------|--------|
| `HANDOFF.md` | Session → session immédiate | 7 jours max | Snapshot état mental |
| `MEMORY.md` | Patterns durables projet | Permanent (consolidé par dream) | Faits + décisions |
| `docs/_memory/**` | Mémoire long-terme classée | Permanent | Markdown + frontmatter |
| `CLAUDE.md` | Règles & configuration | Stable | Doc projet |

Règle de routage : *« cette info est utile dans 6 mois ? »* → MEMORY.md. *« utile pour reprendre demain matin ? »* → HANDOFF.md.

## Critères d'acceptation

- [ ] Skill `~/.claude/skills/ulk-handoff/SKILL.md` créée (avec template HANDOFF.md)
- [ ] Slash command `/ulk:handoff` opérationnelle (3 modes : default / --quick / --read)
- [ ] Hook opt-in `--with-handoff-hook` (Stop + SessionStart)
- [ ] Câblage godspeed (00) Phase 0 — lit HANDOFF.md si présent
- [ ] Câblage 2b3 (08) Phase 5.8 — génère automatiquement
- [ ] Doc dans `framework/agents/_shared/handoff-protocol.md`
- [ ] Mention dans `CLAUDE.md` section *Memory* (sous-section *Handoff continuity*)
- [ ] Test : reprendre une session 48h après — vérifier que godspeed expose HANDOFF.md
- [ ] Spike token : mesurer le delta tokens session reprise avec / sans HANDOFF.md

## Estimation effort

| Étape | Effort |
|-------|--------|
| Spec affinée + template HANDOFF.md | 1h |
| Skill `/ulk:handoff` (3 modes) | 2h |
| Hook Stop + SessionStart | 1h |
| Câblage godspeed + 2b3 | 1h |
| Doc protocole + spike token | 1h |

**Total : 4-6h** — peut tenir en une session focalisée.

## Dépendances

- Aucune CLI externe nouvelle (bash + git suffisent pour le snapshot)
- Hook system Claude Code (déjà utilisé par Auto Dream, Xavier, accountability)

## Risques & mitigations

| Risque | Mitigation |
|--------|------------|
| HANDOFF.md devient une obligation perçue comme bureaucratique | Mode `--quick` (5 lignes) + auto-génération sans friction utilisateur |
| Snapshot inexact (Claude se trompe sur "où on en est") | Source primaire = git status + dernier commit + carte Faru active ; LLM ne complète que les sections subjectives ("en cours", "décisions ouvertes") |
| HANDOFF.md pollue les diffs de commit | Ajouter `docs/_handoff/` à `.gitignore` par défaut, opt-in pour le commit |
| Doublon avec MEMORY.md | Section *"Pas de chevauchement"* du protocole + lint qui vérifie qu'aucune info long-terme ne dérive dans HANDOFF.md |

## Notes Banner

> Cette feature comble une **lacune nette** d'ulk : la continuité immédiate. 2b3 fait du commit-grade, lovecraft fait de l'archéologie, mais personne ne fait *« où j'en suis là »*. Spectre l'a identifié comme commande pivot — on adopte le pattern sans en faire un agent monolithique. Skill + hook = empreinte minimale, gain mesurable.
>
> **Anti-feature** : ne PAS reproduire `/spectre:handoff` à l'identique. Spectre est dans un workflow 7-phases rigide ; ulk garde le routing adaptatif. HANDOFF.md ulk doit aussi mentionner *quels agents ont touché à la session* (trace) pour alimenter Bruce le matin.

## Changelog

- 2026-05-20 · claude · création spec backlog depuis analyse Spectre vs ulk (axe #1)
