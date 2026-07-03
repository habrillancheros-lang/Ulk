---
title: "Note — « désactiver la mémoire auto » (Soyer) vs architecture mémoire ulk"
type: note
status: done
completed: 2026-06-25
assigned: lovecraft
description: Réponse argumentée réutilisable au post LinkedIn d'Alexandre Soyer (« le meilleur hack IA pour Claude Code = désactiver la mémoire automatique »). Positionne l'architecture mémoire ulk (HANDOFF / agent-memory-local / vault lovecraft + Auto Dream) face au toggle natif `autoMemoryEnabled`.
created: 2026-06-25
edited: 2026-06-25
links: []
priority: low
effort: S
tags: [ulk, memory, context-engineering, lovecraft, auto-dream, communication]
---

# Note — « désactiver la mémoire auto » vs architecture mémoire ulk

## Le post (Alexandre Soyer, AI-Driven Dev, LinkedIn)

Thèse : **« le meilleur hack IA pour Claude Code = désactiver la mémoire automatique »** (`autoMemoryEnabled: false` dans `settings.json`). Argument : elle te fait *perdre* du temps en noyant le contexte d'infos inutiles. Solution proposée : skills + harness engineering + workflow de dev devraient vivre dans un dossier versionné (ex. `aidd_docs/`), commité et industrialisé pour l'équipe.

## Verdict

Bon **diagnostic**, mauvaise **généralisation**. Le vrai principe n'est pas *mémoire on/off* mais **mémoire explicite, scoped, versionnée > mémoire implicite, globale, opaque**. ulk implémente déjà la version adulte de ce que Soyer décrit — il jette le bébé avec l'eau du bain ; ulk garde le bébé sous contrôle de version.

## Ce que Soyer rate : le bon découpage = 3 couches selon la durée de vie

| Couche ulk | Durée de vie | Où | Format | Reviewable ? |
|---|---|---|---|---|
| **HANDOFF.md** | ≤ 7 j (reprendre demain) | `docs/_handoff/` | MD, gitignored | snapshot jetable |
| **agent-memory-local** | persistant, scoped agent×user | `~/.claude/agent-memory-local/<agent>/` | MD libre | non versionné |
| **Vault lovecraft** | permanent, classé | `docs/_memory/**` | MD + frontmatter YAML | **oui, dans git** |

Règle de routage (`handoff-protocol.md`) : *« utile dans 6 mois → vault ; utile pour reprendre demain → handoff »*. La mémoire auto native ne fait pas ce tri : tout au même endroit, sans TTL, sans classe.

## Ce que ulk répond pile au grief « tu noies le contexte »

**Auto Dream** (`_shared/auto-dream-protocol.md`) — cycle de consolidation REM-style qui fait le ménage que la mémoire auto ne fait pas :

- **Dédup** : titres normalisés, similarité ≥ 0.85 dans la même catégorie → merge (le reste archivé `superseded_by:`).
- **Décroissance** : confidence `-1/semaine` (plancher 20) ; archivage auto > 90 j non-critique.
- **Normalisation** : « hier », « il y a 3 jours » → dates absolues (calculées depuis `frontmatter.date`).
- **Surface bornée** : `VAULT-DIGEST.md` injecté en session **plafonné à 20 entrées**, filtrées par projet/sévérité/stack → le contexte ne gonfle pas linéairement.
- **Conflits non auto-mergés** : flaggés pour revue humaine (`contradicts: <slug>`), pas avalés en silence.
- **Sandbox triple** : frontmatter `scoped-write` + pré-check bash + diff post-flight → Auto Dream ne touche que `docs/_memory/`.

## L'argument que Soyer ne formule même pas : l'auditabilité

- Mémoire native = store opaque, hors git, format non documenté → tu ignores ce qui entre dans ton prompt.
- Vault ulk = `.md` + frontmatter **dans le repo → en revue de PR**, portable, migrable.

Son slogan « tout dans un dossier commité et industrialisé » = c'est *littéralement* le vault lovecraft. Il décrit la solution d'ulk sans le savoir, mais s'arrête à « désactive le natif » au lieu d'aller jusqu'à « construis une couche mémoire explicite et versionnée ».

## ulk a déjà tranché le débat

`auto-dream-protocol.md` : *« ulk implémente Auto Dream côté projet […]. Aucune dépendance au feature flag Anthropic. Le jour où Claude Code déploie nativement, les deux mécanismes coexistent. »*

ulk ne **désactive** pas la mémoire native — il la rend **redondante** en gardant la source de vérité côté projet, auditable. Plus mûr qu'un toggle off.

## Réponse en une ligne (réutilisable)

> Bonne intuition (le contexte doit être *intentionnel*), mais formulée en hack binaire. La vraie réponse n'est pas « désactive la mémoire » mais « rends-la explicite, scoped et versionnée » — exactement ce que fait la memory loop ulk (`MEMORY.md` → `docs/_memory/` → `VAULT-DIGEST.md`) avec dédup, decay, cap et revue de PR.

## Effet de bord traité

Correction du décalage de doc : `.claude/rules/native-features.md` listait **8 agents** à mémoire + chemin obsolète (`~/.claude/projects/<project>/memory/`). Réaligné sur la liste canonique (`agents-authoring.md`) : **9 agents** (bruce, godspeed, gandalf, task-runner, 2b3, isaac, alex, tony, agathe) + chemin `~/.claude/agent-memory-local/<agent>/`.

## Critères de done

- [x] Carte note argumentée réutilisable
- [x] `native-features.md` corrigé (9 agents, bon chemin, renvoi vers cette carte)
