# LLM Session Best Practices

> Référence canonique : `agents/_shared/context-hygiene-protocol.md` (4 règles obligatoires).

## Les 4 règles d'hygiène de contexte

### Règle 1 — `/rewind` au lieu de corriger
Quand Claude part dans la mauvaise direction, n'essayez pas de le corriger avec un message de plus. La mauvaise tentative reste dans le contexte et pollue tout ce qui suit. **Reculez avec `/rewind` et reformulez.**

### Règle 2 — `/clear` quand vous changez de tâche
Nouvelle tâche = nouvelle session. Règle simple massivement ignorée. Le contexte d'un debug frontend n'a rien à faire dans la session d'implémentation d'une nouvelle feature.

### Règle 3 — Les sub-agents ont leur propre contexte
Un sub-agent démarre avec un contexte propre. Une fois sa tâche accomplie, il retourne uniquement la synthèse à l'agent principal. Le contexte principal reste intact. **Déléguez les explorations lourdes dès le départ.**

### Règle 4 — `/compact` proactif à 50-60%
Le compact automatique se déclenche au-delà de 80%, mais c'est déjà trop tard : Claude est souvent déjà en dérive. **Forcez `/compact` vous-même à 50-60%, avec une instruction claire** sur ce qui doit être préservé.

```
/compact Préserve : décision archi (option B), fichiers en édition
(src/auth.ts), bug en cours (#A042). Oublie les pistes abandonnées.
```

---

## La règle des 50%
- Ne JAMAIS dépasser 50% de contexte et espérer de bons résultats
- Utiliser `/compact` proactif à 50-60% (Règle 4) ou `/clear` à 40% si la tâche est terminée
- Persister l'état externe (issues, docs/todo.md) avant `/clear`
- Utiliser des sub-agents pour explorer (Règle 3) — ne pollue pas le contexte principal

## Une session = une tâche
- Ne pas chaîner des tâches sans rapport dans la même session
- Chaque tâche : start → implement → commit → `/clear` (Règle 2)

## Workflow prévisible
1. **START** : lire la tâche depuis issue/todo
2. **RESEARCH** (sub-agent) : explorer le code, identifier les impacts (Règle 3)
3. **PLAN** (sub-agent) : proposer une approche, lister les étapes
4. **IMPLEMENT** : exécuter le plan, tester, commit
5. **REVIEW** : vérifier, mettre à jour issue/todo, `/clear` (Règle 2)

## Checklist avant `/clear`
- [ ] Changements committés (`git status` propre)
- [ ] Issue/todo.md mis à jour
- [ ] Prochaines étapes documentées
- [ ] État externe synchronisé (Linear, Notion, GitHub)

## Checklist avant `/compact` proactif
- [ ] Identifier ce qui doit être préservé (décisions, fichiers en cours, bug courant)
- [ ] Lister explicitement ce qui peut être oublié (pistes abandonnées, explorations initiales)
- [ ] Lancer `/compact` avec ces instructions

## Détection du moment où il faut basculer

| Signal | Action |
|--------|--------|
| Claude propose une mauvaise approche | `/rewind` + reformuler (Règle 1) |
| Tâche A terminée → tâche B (sans rapport) | `/clear` (Règle 2) |
| "Trop de résultats" dans une recherche | sub-agent (Règle 3) |
| Réponses qui deviennent génériques | `/compact` immédiat (Règle 4) |
| Claude oublie ce qui a été dit il y a 5 prompts | `/compact` ou `/clear` selon avancement |
| Contexte > 50% | `/compact` proactif (Règle 4) |
| Contexte > 80% | `/clear` immédiat |

## Anti-Patterns

| Pattern | Problème | Solution |
|---------|----------|----------|
| "Buddy mode" | Contexte qui dérive sans avancer | Échanges transactionnels |
| Corriger au lieu de rewind | Pollution durable | `/rewind` (Règle 1) |
| Exploration infinie en main | Contexte saturé | Sub-agents (Règle 3) |
| Multi-tasking | Pollution croisée | Une tâche par session (Règle 2) |
| Attendre les 80% | Déjà en dérive | `/compact` proactif à 50-60% (Règle 4) |
| Ignorer le % | Context rot garanti | Surveiller et `/compact`/`/clear` |

## Commandes Gandalf
- `gandalf` — Health check complet (vérifie les 4 règles)
- `gandalf status` — Évaluation rapide du contexte
- `gandalf save` — Guide pour persister l'état avant `/clear`
- `gandalf rules` — Rappel des 4 règles d'hygiène

## Skill `/context-audit`
- Score de santé contexte 0-100
- Détecte le token waste (MCP inutiles, CLAUDE.md bloaté, skills surdimensionnées)
- Vérifie le respect des 4 règles d'hygiène de contexte
