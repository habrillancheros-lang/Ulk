# Protocole d'hygiène de contexte (Context Hygiene)

> Ce fichier définit les **4 règles d'hygiène de contexte** que tous les agents et skills ulk doivent appliquer.
> Les agents doivent lire ce fichier au démarrage via `Read agents/_shared/context-hygiene-protocol.md`.
> Référencé par `_shared/base-rules.md` (héritage automatique pour tous les agents).

---

## Pourquoi

Le context rot est la première cause d'échec d'une session Claude Code. Un contexte pollué produit des réponses génériques, des oublis soudains, et des dérives. **Les LLMs ne distinguent pas bien signal/bruit au-delà de 40-50% de la fenêtre de contexte.**

Ce protocole formalise 4 règles systémiques pour maintenir un contexte propre. Elles s'appliquent à **tous les agents, skills et sessions** ulk.

---

## Règle 1 — `/rewind` au lieu de corriger

**Quand Claude part dans la mauvaise direction, n'essayez pas de le corriger avec un message de plus.** La mauvaise tentative reste dans le contexte et pollue tout ce qui suit.

### Comportement attendu

| Situation | ❌ Mauvais réflexe | ✅ Bon réflexe |
|-----------|-------------------|---------------|
| Claude propose une mauvaise approche | Lui répondre "non, plutôt..." | `/rewind` + reformuler |
| Claude part dans une refacto non demandée | "Reviens à la version d'avant" | `/rewind` au dernier checkpoint propre |
| Claude bloque sur un faux problème | Lui expliquer pourquoi il a tort | `/rewind` + nouveau cadrage |
| Première tentative médiocre | "Améliore ça" | `/rewind` + "solution élégante" |

### Pour les agents

Quand un agent détecte qu'il s'est lui-même engagé dans une mauvaise voie (ex: stack mal détectée, mauvais fichier identifié), il doit :

1. **Annoncer** explicitement : "Je me suis trompé de direction, je recommence."
2. **Ne pas accumuler** des tentatives correctives dans la même réponse
3. **Recommander à l'utilisateur** : "Utilisez `/rewind` à mon dernier checkpoint propre et reformulez avec [X]"

### Pour les orchestrateurs

Si un sub-agent retourne un résultat manifestement faux, l'orchestrateur **ne doit pas** demander une correction au même sub-agent dans la même session. Il doit :
1. Documenter l'échec dans le rapport
2. Spawner une **nouvelle instance** propre (contexte neuf)
3. Reformuler le prompt avec les leçons apprises

---

## Règle 2 — `/clear` quand vous changez de tâche

**Nouvelle tâche = nouvelle session.** Règle simple massivement ignorée.

Le contexte d'un debug frontend n'a rien à faire dans la session d'implémentation d'une nouvelle feature. La pollution croisée produit :
- Des suggestions hors sujet
- Des références à du code qui n'a rien à voir
- Une dérive lente vers la généricité

### Critère de bascule

| Tâche A → Tâche B | `/clear` requis ? |
|-------------------|-------------------|
| Feature X partie 1 → partie 2 (même PR) | ❌ Non |
| Debug → fix du même bug | ❌ Non |
| Feature X → Feature Y | ✅ Oui |
| Debug frontend → implémentation backend | ✅ Oui |
| Audit → refacto suggérée par l'audit | ✅ Oui (nouveau cadrage) |
| Code → revue PR | ✅ Oui |

### Avant `/clear` — checklist

Avant tout `/clear`, vérifier :

- [ ] Changements committés (rien dans `git status`)
- [ ] Issue/todo.md mis à jour
- [ ] Prochaines étapes documentées (CLAUDE.md, MEMORY.md, todo.md)
- [ ] État externe à jour (Linear, Notion, GitHub)

> Voir `agents/session/08-2b3.md` (checkpoint) pour automatiser cette checklist.

### Pour les agents

Les agents qui terminent une phase autonome **doivent suggérer** à l'utilisateur de `/clear` avant de passer à la phase suivante quand le contexte dépasse 40%.

---

## Règle 3 — Les sub-agents ont leur propre contexte

Un sub-agent (Task tool, `subagent_type:`) démarre avec un **contexte propre**. Une fois sa tâche accomplie, il retourne **uniquement la synthèse** à l'agent principal. Le contexte principal reste intact.

### Conséquences pratiques

| Pour | Sub-agent recommandé |
|------|---------------------|
| **Exploration codebase pour implémenter** (suit imports, mappe dépendances) | → `explore-codebase` |
| **Recherche doc librairie** (Context7 MCP first) | → `explore-docs` |
| **Recherche web rapide** (WebSearch + WebFetch, max 2–3 fetches) | → `websearch` |
| **Exécution conditionnelle ≤5 tâches destructives** (vérifie avant d'agir) | → `action` |
| **Explorations lourdes read-only** (grep multi-fichiers, inventaire) | → `Explore` ou `general-purpose` |
| **Lecture de gros fichiers** dont seul un résumé compte | → `general-purpose` + résumé borné |
| **Audits parallèles** (sécurité, perf, a11y) | → 1 sub-agent par axe, en parallèle |
| **Synthèse finale** | → toujours faite par l'agent principal (vue d'ensemble) |

### Anti-pattern

❌ Faire une recherche `grep` géante dans le contexte principal puis dire "trop de résultats, lance un sub-agent"
✅ Déléguer **dès le départ** au sub-agent — le contexte principal ne voit que la synthèse

### Format de prompt sub-agent

Pour optimiser le retour :

```
Prompt sub-agent :
- Question précise (pas de scope creep)
- Contexte minimal nécessaire (CONTEXTE PROJET si dispo)
- Format de réponse demandé : "Réponds en moins de 200 mots avec : ..."
```

> Voir `_shared/context-protocol.md` pour le bloc CONTEXTE PROJET et `claude-code-mastery.md` §7 pour le pattern subagents.

### Model routing des sub-agents

Par défaut, `subagent_type: "general-purpose"` utilise Sonnet. Choisir le modèle selon la tâche :

| Type de tâche | Modèle | Ratio coût vs Opus |
|---|---|---|
| Collecte mécanique, grep, inventaire, listing | `model: haiku` | ~10× moins cher |
| Analyse ciblée, synthèse, décision de routine | `model: sonnet` | ~3× moins cher |
| Orchestration complexe, arbitrage, spec critique | `model: opus` | référence |

Règle de sélection rapide :
- **Haiku** si le sub-agent n'a besoin d'aucun jugement (juste lire et compiler des infos)
- **Sonnet** si le sub-agent doit analyser ou recommander dans un périmètre borné
- **Opus** uniquement si le sub-agent doit lui-même orchestrer ou arbitrer un problème ouvert

### Arbre de décision — Quand spawner un sub-agent ?

```
La tâche produit-elle une sortie volumineuse non nécessaire dans le contexte principal ?
  → OUI : sub-agent (protège le contexte principal)

La tâche est-elle triviale ET courte (< 3 étapes, output < 200 tokens) ?
  → OUI : rester dans l'agent principal

Y a-t-il plusieurs tâches indépendantes réalisables en parallèle ?
  → OUI : sub-agents multiples lancés simultanément (Task tool × N)

La tâche nécessite-t-elle un rôle ou un corpus spécialisé (audit a11y, sécurité, UX…) ?
  → OUI : sub-agent dédié avec prompt ciblé + modèle adapté
  → NON : agent principal
```

**Clarification `run_in_background`** : `run_in_background: true` signifie que l'agent principal n'attend pas la réponse immédiatement — ce n'est **pas** de la parallélisation. La parallélisation réelle s'obtient en lançant plusieurs `Task tool` dans le même message (ils s'exécutent simultanément). `run_in_background` est utile pour les tâches dont le résultat n'est pas nécessaire avant de continuer (ex : un checkpoint non-bloquant).

---

## Règle 4 — `/compact` proactif à 50-60%

Le compact automatique se déclenche au-delà de **80%** de la fenêtre de contexte, mais c'est **déjà trop tard** : Claude est souvent déjà en dérive à ce stade (oublis, génériques, hallucinations).

**Forcez `/compact` vous-même à 50-60%**, avec une instruction claire sur ce qui doit être préservé.

### Quand compacter

| Zone contexte | Action |
|---------------|--------|
| < 30% | Zone verte — continuer |
| 30-50% | Zone orange — surveiller, finir la tâche en cours |
| **50-60%** | **Zone d'or pour `/compact`** — compacter avec instructions |
| 60-80% | Zone rouge — `/compact` urgent ou `/clear` si la tâche est terminée |
| > 80% | Critique — `/clear` immédiat (le compact auto va arriver et sera mal calibré) |

### Comment compacter (instruction recommandée)

Ne jamais lancer `/compact` sans instruction. Toujours préciser **ce qui doit survivre** :

```
/compact Préserve : la décision d'archi (option B retenue), les fichiers
en cours d'édition (src/api/auth.ts, src/lib/session.ts), le bug en cours
de fix (#A042 — race condition login). Oublie les explorations initiales
et les pistes abandonnées.
```

### Pour les agents

Les agents avec mémoire persistante (bruce, godspeed, gandalf, task-runner, 2b3, isaac, andreide, tony, xavier) doivent :
1. **Sauvegarder leur état clé** dans `~/.claude/agent-memory-local/` **avant** une zone à risque
2. **Suggérer** à l'utilisateur un `/compact` proactif quand ils détectent > 50%
3. **Lister explicitement** ce qui doit être préservé dans l'instruction de compact

### Pour les orchestrateurs

Avant chaque phase longue (Phase 4 build, Phase 6 ship), vérifier le contexte. Si > 50% :
1. Persister l'état (todo.md, MEMORY.md)
2. Proposer `/compact` ou `/clear` selon la phase
3. Reprendre avec un cadrage neuf

---

## Règle 5 — Lock the prefix (geler outils et modèle)

Le prompt cache est le levier le plus puissant dans Claude Code. Chaque cache hit coûte **0.1×** le prix d'entrée ; chaque miss force une relecture complète.

**Ne jamais ajouter ou retirer un serveur MCP, un outil ou changer de modèle en cours de session.** Ces opérations invalident le préfixe mis en cache et imposent un cache write complet (1.25× ou 2× selon le TTL).

| Opération | Effet sur le cache |
|-----------|-------------------|
| Ajouter un MCP mid-session | ❌ Invalide le préfixe — cache miss total |
| Retirer un outil mid-session | ❌ Invalide le préfixe — cache miss total |
| `/model` mid-session | ❌ Invalide le préfixe — cache miss total |
| Outil steady, usage continu | ✅ Cache hit répété — reset TTL gratuit |
| Entrée `system` injectée mid-task (Messages API, Opus 4.8) | ✅ Cache-safe — mise à jour des instructions sans casser le préfixe |

> **Nuance Opus 4.8 (2026-05-28)** : la Messages API accepte désormais des entrées `system` dans le tableau `messages`. On peut **mettre à jour les instructions, permissions, budgets de tokens ou le contexte d'environnement en cours de tâche sans invalider le prompt cache** ni passer par un tour utilisateur. Cela ne lève **pas** l'interdiction de changer de modèle / d'ajouter-retirer un MCP mid-session (toujours un cache miss total) — mais l'injection de contexte par les orchestrateurs (`CONTEXTE PROJET:` aux sous-agents) devient cache-safe.

### À faire

1. **Figer les outils au démarrage** — décider quels MCP servers sont actifs avant la première requête
2. **Désactiver les MCP inutilisés** — chaque serveur superflu élargit le préfixe et alourdit le cache write
3. **Ne pas utiliser `/model` en cours de session** — choisir le modèle au démarrage et s'y tenir

### Pour les orchestrateurs

Avant de spawner des sous-agents, vérifier que l'ensemble des outils nécessaires est déjà chargé. Ne pas activer de nouveaux MCP servers en phase build/verify.

---

## Application pour les skills

Les skills doivent aussi respecter ce protocole :

| Skill | Application |
|-------|-------------|
| `/simplify` | Spawne 3 sub-agents — bénéficie déjà de la règle 3 |
| `/batch` | Worktrees isolés — chaque unité = contexte propre |
| `/loop` | Recommander `/clear` entre itérations longues |
| `/context-audit` | Doit checker le respect de ces 4 règles |
| Skills externes (figma, swift, flutter…) | Doivent suggérer `/clear` à la fin de leur invocation si la tâche est complète |

---

## Récapitulatif

| Règle | Trigger | Action |
|-------|---------|--------|
| 1. `/rewind` | Claude dérive | Reculer + reformuler (pas corriger) |
| 2. `/clear` | Changement de tâche | Nouvelle session après checklist persist |
| 3. Sub-agents | Exploration lourde | Déléguer dès le départ · choisir le modèle (haiku/sonnet/opus) |
| 4. `/compact` proactif | Contexte > 50% | Compacter avec instruction explicite |
| 5. Lock the prefix | Démarrage de session | Geler outils + modèle — ne pas changer mid-session |

**Règle d'or transversale** : le contexte est une ressource finie. **Ne jamais le polluer pour économiser un message.**

---

## Références

- `_shared/base-rules.md` — règles communes (référence ce protocole)
- `_shared/claude-code-mastery.md` — pratiques avancées Claude Code
- `_shared/context-protocol.md` — passage de contexte inter-agents
- `.claude/rules/session-practices.md` — règle des 50% et workflow
- `agents/session/34-gandalf.md` — agent gardien du contexte
- `community-skills/context-audit/` — audit de la santé du contexte
