# Protocole Agent Teams

> Ce fichier définit comment les orchestrateurs peuvent utiliser les Agent Teams
> (équipes d'agents) comme alternative aux subagents pour le travail parallèle.
> Fonctionnalité expérimentale : nécessite `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS`.

---

## Qu'est-ce que les Agent Teams ?

Les Agent Teams permettent de coordonner **plusieurs sessions Claude Code indépendantes**
travaillant ensemble. Une session agit comme **lead** (coordinateur), les autres comme
**teammates** (coéquipiers).

### Différences avec les Subagents

| | Subagents | Agent Teams |
|---|---|---|
| **Contexte** | Propre fenêtre, résultat retourné au parent | Propre fenêtre, complètement indépendant |
| **Communication** | Rapport au parent uniquement | Les teammates communiquent entre eux |
| **Coordination** | L'agent principal gère tout | Liste de tâches partagée + auto-coordination |
| **Meilleur pour** | Tâches ciblées où seul le résultat compte | Travail complexe nécessitant discussion |
| **Coût tokens** | Plus bas : résultats résumés | Plus élevé : chaque teammate = instance Claude |

### Quand utiliser les Agent Teams

**Cas favorables :**
- **Recherche et revue** : plusieurs angles d'investigation simultanés
- **Nouveaux modules** : chaque teammate possède une pièce indépendante
- **Debug multi-hypothèses** : théories concurrentes testées en parallèle
- **Cross-layer** : frontend, backend, tests, chacun avec son teammate

**Quand NE PAS utiliser :**
- Tâches séquentielles avec dépendances fortes
- Modifications sur les mêmes fichiers
- Tâches simples (overhead de coordination > bénéfice)

---

## Activation

Ajouter dans `settings.json` :

```json
{
  "env": {
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
  }
}
```

---

## Architecture d'une équipe

| Composant | Rôle |
|---|---|
| **Lead** | Session principale qui crée l'équipe, spawne les teammates, coordonne |
| **Teammates** | Instances Claude Code séparées travaillant sur des tâches assignées |
| **Task list** | Liste partagée de tâches que les teammates réclament et complètent |
| **Mailbox** | Système de messagerie inter-agents |

### Stockage local

- Config équipe : `~/.claude/teams/{team-name}/config.json`
- Tâches : `~/.claude/tasks/{team-name}/`

---

## Modes d'affichage

| Mode | Description | Prérequis |
|---|---|---|
| **in-process** | Tous les teammates dans le terminal principal, Shift+Up/Down pour naviguer | Aucun |
| **split panes** | Chaque teammate dans son propre panneau | tmux ou iTerm2 |
| **auto** (défaut) | Split si tmux détecté, sinon in-process | — |

---

## Patterns pour les Orchestrateurs ulk

### Pattern 1 : Audit Parallèle (blackemperor mode=audit)

```
Créer une équipe d'agents pour auditer ce repository.
Spawner 3 reviewers :
- Un focalisé sur la qualité du code et l'architecture
- Un vérifiant la performance (bundle, Core Web Vitals, backend)
- Un validant l'accessibilité WCAG 2.1/2.2
Chacun génère son rapport dans docs/audits/.
```

**Avantages vs subagents :** Les auditeurs peuvent se partager des findings
et ajuster leur analyse en fonction des découvertes des autres.

### Pattern 2 : Debug Multi-Hypothèses (robocop)

```
Spawner 3 teammates pour investiguer ce bug.
Chacun explore une hypothèse différente.
Qu'ils discutent entre eux pour invalider les théories.
Mettre à jour le diagnostic avec le consensus.
```

### Pattern 3 : Revue de Code Parallèle (pre-release)

```
Créer une équipe pour la revue pré-release de la PR #XX.
Spawner 3 reviewers :
- Un focalisé sur les implications sécurité
- Un vérifiant l'impact performance
- Un validant la couverture de tests
Synthétiser les findings en GO/NO-GO.
```

### Pattern 4 : Feature Multi-Layer (c3po)

```
Créer une équipe pour implémenter [feature].
Spawner des teammates :
- Un pour le backend/API
- Un pour le frontend/UI
- Un pour les tests
Chacun travaille sur des fichiers différents, se coordonnent via la task list.
```

---

## Règles pour les Orchestrateurs

### 1. Proposer le mode Team quand pertinent

Quand un orchestrateur détecte un workflow parallélisable, il doit proposer :

```
🤖 Ce workflow est parallélisable.

Options :
1. **Mode subagent** (défaut) - Plus rapide, moins de tokens
2. **Mode Agent Team** - Coordination inter-agents, discussion
   ⚠️ Nécessite CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1

Que préférez-vous ?
```

### 2. Éviter les conflits de fichiers

**Règle absolue** : Deux teammates ne doivent JAMAIS modifier le même fichier.

```
Phase parallèle (Agent Teams) :
  teammate-code   → docs/audits/audit-code-YYYYMMDD.md (son fichier)
  teammate-perf   → docs/audits/audit-perf-YYYYMMDD.md (son fichier)
  teammate-a11y   → docs/audits/audit-a11y-YYYYMMDD.md (son fichier)

Phase consolidation (Lead seul) :
  lead → lit les 3 rapports
  lead → met à jour docs/spec.md (une seule écriture)
  lead → met à jour docs/todo.md (une seule écriture)
```

### 3. Contexte aux teammates

Les teammates chargent le contexte projet automatiquement (CLAUDE.md, MCP, skills),
mais ils ne reçoivent PAS l'historique de conversation du lead.

Inclure le contexte dans le prompt de spawn :

```
Spawner un teammate security-reviewer avec le prompt :
"Audite le module d'authentification à src/auth/.
CONTEXTE PROJET:
- Stack: Next.js 14 + App Router
- Langages: TypeScript
- DB: PostgreSQL via Prisma
- Auth: JWT + httpOnly cookies
Concentre-toi sur la validation des inputs, la gestion des tokens,
et les sessions. Génère ton rapport dans docs/audits/audit-security-YYYYMMDD.md."
```

### 4. Dimensionner les tâches

| Taille | Problème | Solution |
|---|---|---|
| Trop petite | Overhead coordination > bénéfice | Utiliser un subagent |
| Trop grande | Teammates travaillent trop longtemps sans check-in | Découper en 5-6 tâches |
| Juste | Unité autonome avec livrable clair | Fonction, fichier test, rapport |

### 5. Mode Delegate

Quand le lead doit UNIQUEMENT coordonner (pas implémenter) :
- Activer le mode Delegate (`shift+tab` après création de l'équipe)
- Le lead ne peut que : spawner, messager, gérer les tâches
- Utile pour les gros orchestrateurs (blackemperor, c3po)

### 6. Plan Approval

Pour les tâches risquées, exiger l'approbation du plan :

```
Spawner un teammate architecte pour refactorer le module auth.
Exiger l'approbation du plan avant de modifier quoi que ce soit.
```

Le teammate travaille en mode lecture seule jusqu'à approbation du lead.

---

## Cycle de vie d'une équipe

```
1. CRÉATION     : Lead crée l'équipe avec la description du travail
2. SPAWN        : Lead spawne les teammates avec prompts détaillés
3. TRAVAIL      : Teammates travaillent, communiquent, réclament des tâches
4. SYNTHÈSE     : Lead rassemble les résultats
5. SHUTDOWN     : Lead demande aux teammates de s'arrêter
6. CLEANUP      : Lead nettoie les ressources partagées
```

### Commandes de gestion

| Action | Comment |
|---|---|
| Voir les teammates | Shift+Up/Down (in-process) |
| Messager un teammate | Sélectionner + taper |
| Messager tous | "broadcast: [message]" |
| Arrêter un teammate | "Demande à [nom] de s'arrêter" |
| Nettoyer l'équipe | "Nettoie l'équipe" |

---

## Limitations Connues

1. **Pas de résumé de session** : `/resume` ne restaure pas les teammates in-process
2. **Statut des tâches** : Peut être en retard, vérifier manuellement si bloqué
3. **Shutdown lent** : Teammates finissent leur requête en cours avant de s'arrêter
4. **Une équipe par session** : Nettoyer avant d'en créer une nouvelle
5. **Pas d'imbrication** : Les teammates ne peuvent pas spawner d'autres teammates
6. **Lead fixe** : Impossible de changer le lead en cours de session
7. **Permissions héritées** : Tous les teammates héritent des permissions du lead

---

## Intégration avec le protocole de contexte

Les Agent Teams complètent le `context-protocol.md` existant :

```
AVEC SUBAGENTS (défaut) :
  orchestrateur → lance subagent avec CONTEXTE PROJET
  subagent → travaille → retourne résultat
  orchestrateur → synthétise

AVEC AGENT TEAMS :
  lead → spawne teammates avec CONTEXTE PROJET
  teammates → travaillent + communiquent entre eux
  lead → attend + synthétise
  lead → consolide fichiers partagés
```

Le bloc `CONTEXTE PROJET` reste le même format dans les deux cas.
La différence est que les teammates peuvent enrichir mutuellement leurs analyses.

---

## Anti-patterns

| Anti-pattern | Problème | Solution |
|---|---|---|
| Team pour une tâche simple | Overhead inutile, tokens gaspillés | Utiliser un subagent |
| Teammates sur les mêmes fichiers | Conflits d'écriture, données perdues | Séparer les fichiers strictement |
| Pas de synthèse par le lead | Résultats éparpillés, rien de consolidé | Lead consolide toujours |
| Trop de teammates | Coordination exponentiellement complexe | Max 5 teammates |
| Broadcast excessif | Coût token multiplié par N teammates | Messager directement |
| Laisser tourner sans supervision | Effort gaspillé si déviation | Check-in régulier |
