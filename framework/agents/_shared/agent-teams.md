# Protocole Agent Teams

> Ce fichier définit comment les orchestrateurs ulk utilisent les Agent Teams
> pour le travail parallèle coordonné. Basé sur la documentation officielle :
> https://code.claude.com/docs/en/agent-teams
>
> Fonctionnalité **expérimentale** : nécessite `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS`.

---

## Qu'est-ce que les Agent Teams ?

Les Agent Teams coordonnent **plusieurs sessions Claude Code indépendantes**
travaillant ensemble. Une session agit comme **lead** (coordinateur), les autres
comme **teammates** (coéquipiers). Chaque teammate a sa propre fenêtre de contexte
et peut communiquer directement avec les autres teammates.

Contrairement aux subagents (qui tournent dans une seule session et ne peuvent
que rapporter au parent), les teammates échangent entre eux, se challengent,
et se coordonnent via une liste de tâches partagée.

### Différences avec les Subagents

| | Subagents | Agent Teams |
|---|---|---|
| **Contexte** | Propre fenêtre, résultat retourné au parent | Propre fenêtre, complètement indépendant |
| **Communication** | Rapport au parent uniquement | Les teammates communiquent entre eux |
| **Coordination** | L'agent principal gère tout | Liste de tâches partagée + auto-coordination |
| **Meilleur pour** | Tâches ciblées où seul le résultat compte | Travail complexe nécessitant discussion et collaboration |
| **Coût tokens** | Plus bas : résultats résumés | Plus élevé : chaque teammate = instance Claude séparée |

### Quand utiliser les Agent Teams

**Cas favorables :**
- **Recherche et revue** : plusieurs angles d'investigation simultanés, findings partagés
- **Nouveaux modules** : chaque teammate possède une pièce indépendante
- **Debug multi-hypothèses** : théories concurrentes testées en parallèle, débat adversarial
- **Cross-layer** : frontend, backend, tests — chacun avec son teammate

**Quand NE PAS utiliser :**
- Tâches séquentielles avec dépendances fortes
- Modifications sur les mêmes fichiers
- Tâches simples (overhead de coordination > bénéfice)
- Budget tokens limité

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

Ou dans l'environnement shell :

```bash
export CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1
```

---

## Démarrer une équipe

Demander à Claude de créer une équipe en langage naturel. Claude crée l'équipe,
spawne les teammates et coordonne le travail.

```
Créer une équipe d'agents pour auditer ce repository.
Spawner 3 reviewers :
- Un focalisé sur la qualité du code
- Un vérifiant la performance
- Un validant l'accessibilité
```

Claude peut aussi **proposer** une équipe s'il juge que la tâche bénéficierait
du travail parallèle. L'utilisateur confirme avant la création.

---

## Modes d'affichage

| Mode | Description | Prérequis |
|---|---|---|
| **in-process** | Tous les teammates dans le terminal principal | Aucun |
| **split panes** | Chaque teammate dans son propre panneau visible | tmux ou iTerm2 |
| **auto** (défaut) | Split si tmux détecté, sinon in-process | — |

### Configuration

Dans `settings.json` :

```json
{
  "teammateMode": "in-process"
}
```

Ou en ligne de commande :

```bash
claude --teammate-mode in-process
```

### Split panes

Nécessite **tmux** ou **iTerm2** avec le CLI `it2`. Non supporté dans le terminal
intégré de VS Code, Windows Terminal, ou Ghostty.

---

## Contrôler l'équipe

### Spécifier teammates et modèles

Claude décide du nombre de teammates selon la tâche, ou spécifier explicitement :

```
Créer une équipe avec 4 teammates pour refactorer ces modules en parallèle.
Utiliser Sonnet pour chaque teammate.
```

### Exiger l'approbation du plan

Pour les tâches risquées, exiger l'approbation du plan avant implémentation :

```
Spawner un teammate architecte pour refactorer le module auth.
Exiger l'approbation du plan avant de modifier quoi que ce soit.
```

Le teammate travaille en mode lecture seule (plan) jusqu'à ce que le lead approuve.
Si le lead rejette, le teammate révise et resoumet. Une fois approuvé, le teammate
implémente.

Le lead prend les décisions d'approbation de manière autonome. Pour influencer
son jugement, donner des critères : "n'approuver que les plans incluant des tests"
ou "rejeter les plans qui modifient le schéma DB".

### Mode Delegate

Sans le mode Delegate, le lead peut parfois implémenter lui-même au lieu d'attendre
les teammates. Le mode Delegate restreint le lead aux outils de coordination uniquement :
spawner, messager, gérer les tâches, shutdown.

**Activation** : `shift+tab` après création de l'équipe pour cycler vers le mode Delegate.

Utile pour les gros orchestrateurs (blackemperor, bruce) qui doivent rester en
pure coordination.

### Parler aux teammates directement

Chaque teammate est une session Claude Code complète et indépendante.

**En mode in-process :**
- `Shift+Up/Down` : sélectionner un teammate
- Taper pour envoyer un message au teammate sélectionné
- `Enter` : voir la session d'un teammate
- `Escape` : interrompre le tour actuel du teammate
- `Ctrl+T` : basculer la liste de tâches

**En mode split panes :**
- Cliquer dans le panneau d'un teammate pour interagir directement

### Assigner et réclamer des tâches

La liste de tâches partagée coordonne le travail. Les tâches ont trois états :
**pending**, **in progress**, **completed**. Les tâches peuvent dépendre d'autres
tâches — une tâche pending avec des dépendances non résolues ne peut pas être
réclamée.

- **Assignation par le lead** : dire au lead quelle tâche donner à quel teammate
- **Auto-réclamation** : après avoir fini une tâche, un teammate prend la prochaine
  tâche non assignée et non bloquée

La réclamation de tâches utilise le **file locking** pour éviter les race conditions.

### Arrêter un teammate

```
Demande au teammate researcher de s'arrêter
```

Le lead envoie une demande d'arrêt. Le teammate peut accepter (arrêt gracieux) ou
refuser avec une explication.

### Nettoyer l'équipe

```
Nettoie l'équipe
```

Le cleanup vérifie qu'il n'y a plus de teammates actifs — il échoue si des
teammates tournent encore. Arrêter les teammates d'abord, puis cleanup.

**Important** : Toujours utiliser le **lead** pour nettoyer. Les teammates ne
doivent pas exécuter le cleanup car leur contexte d'équipe peut ne pas se résoudre
correctement.

---

## Architecture

### Composants

| Composant | Rôle |
|---|---|
| **Lead** | Session principale qui crée l'équipe, spawne les teammates, coordonne |
| **Teammates** | Instances Claude Code séparées travaillant sur des tâches assignées |
| **Task list** | Liste partagée de tâches que les teammates réclament et complètent |
| **Mailbox** | Système de messagerie inter-agents |

### Stockage local

- Config équipe : `~/.claude/teams/{team-name}/config.json`
- Tâches : `~/.claude/tasks/{team-name}/`

Le fichier config contient un tableau `members` avec le nom, l'ID agent et le type
de chaque teammate. Les teammates peuvent lire ce fichier pour découvrir les autres
membres.

### Permissions

Les teammates héritent des permissions du lead au spawn. Si le lead utilise
`--dangerously-skip-permissions`, tous les teammates aussi. Après le spawn,
on peut changer le mode d'un teammate individuellement, mais on ne peut pas définir
des modes par-teammate au moment du spawn.

### Contexte et communication

Chaque teammate a sa **propre fenêtre de contexte**. Au spawn, un teammate charge
le même contexte projet qu'une session normale : CLAUDE.md, serveurs MCP, skills.
Il reçoit aussi le prompt de spawn du lead. L'historique de conversation du lead
ne se transmet **PAS**.

**Partage d'information :**
- **Livraison automatique** : les messages sont livrés automatiquement aux
  destinataires (pas de polling)
- **Notifications idle** : quand un teammate finit et s'arrête, il notifie
  automatiquement le lead
- **Liste de tâches partagée** : tous les agents voient le statut des tâches

**Types de messages :**
- **message** : envoyer à un teammate spécifique
- **broadcast** : envoyer à tous les teammates simultanément (utiliser avec
  parcimonie — coût multiplié par N teammates)

### Coût en tokens

Les Agent Teams consomment significativement plus de tokens qu'une session unique.
Chaque teammate a sa propre fenêtre de contexte, et l'usage scale avec le nombre
de teammates actifs. Pour la recherche, la revue et les nouvelles features, le
surplus est généralement justifié. Pour les tâches routinières, une session unique
est plus efficace.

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

**Avantages vs subagents :** Les auditeurs partagent leurs findings en temps réel
et ajustent leur analyse en fonction des découvertes des autres.

### Pattern 2 : Debug Multi-Hypothèses (robocop)

```
Spawner 5 teammates pour investiguer ce bug.
Chacun explore une hypothèse différente.
Qu'ils discutent entre eux pour invalider les théories,
comme un débat scientifique.
Mettre à jour le diagnostic avec le consensus.
```

La structure de débat est le mécanisme clé. L'investigation séquentielle souffre
d'ancrage : une fois une théorie explorée, l'investigation suivante est biaisée.
Avec plusieurs investigateurs indépendants qui se challengent mutuellement,
la théorie survivante a plus de chances d'être la vraie cause.

### Pattern 3 : Revue de Code Parallèle (pre-release)

```
Créer une équipe pour la revue de la PR #XX.
Spawner 3 reviewers :
- Un focalisé sur les implications sécurité
- Un vérifiant l'impact performance
- Un validant la couverture de tests
Qu'ils rapportent chacun leurs findings.
```

Chaque reviewer travaille sur la même PR mais applique un filtre différent.
Le lead synthétise les findings après qu'ils aient terminé.

### Pattern 4 : Feature Multi-Layer (bruce)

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
Ce workflow est parallélisable.

Options :
1. **Subagents** (défaut) - Plus rapide, moins de tokens
2. **Agent Team** - Coordination inter-agents, discussion, findings croisés
   Nécessite CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1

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

> **Échange par fichiers (token economy)** : les teammates écrivent leurs rapports
> détaillés dans des fichiers (workspace `.ulk/handoff/`, cf.
> `subagent-handoff-protocol.md`) ; le lead lit les **résumés ≤ 15 lignes** et n'ouvre le
> détail que si nécessaire. Pour reviewer un gros diff, passer par `review-package.sh`
> plutôt que de coller le diff dans le prompt.

### 3. Donner du contexte aux teammates

Les teammates chargent le contexte projet automatiquement (CLAUDE.md, MCP, skills),
mais ils ne reçoivent **PAS** l'historique de conversation du lead. Inclure les
détails spécifiques à la tâche dans le prompt de spawn :

```
Spawner un teammate security-reviewer avec le prompt :
"Audite le module d'authentification à src/auth/.
Focus sur la gestion des tokens, les sessions, et la validation des inputs.
L'app utilise des JWT stockés dans des cookies httpOnly.
Rapporter les issues avec des niveaux de sévérité.
Générer le rapport dans docs/audits/audit-security-YYYYMMDD.md."
```

### 4. Dimensionner les tâches

| Taille | Problème | Solution |
|---|---|---|
| Trop petite | Overhead coordination > bénéfice | Utiliser un subagent |
| Trop grande | Teammates travaillent trop longtemps sans check-in | Découper en 5-6 tâches par teammate |
| Juste | Unité autonome avec livrable clair | Fonction, fichier test, rapport |

### 5. Mode Delegate pour les orchestrateurs

Quand le lead doit UNIQUEMENT coordonner (pas implémenter) :
- Activer le mode Delegate (`shift+tab` après création de l'équipe)
- Le lead ne peut que : spawner, messager, gérer les tâches, shutdown
- Recommandé pour blackemperor et bruce en mode Agent Team

### 6. Attendre que les teammates finissent

Le lead peut parfois commencer à implémenter au lieu d'attendre les teammates.
Si cela arrive :

```
Attends que tes teammates aient terminé leurs tâches avant de continuer
```

---

## Cycle de vie d'une équipe

```
1. CRÉATION     : Lead crée l'équipe avec la description du travail
2. SPAWN        : Lead spawne les teammates avec prompts détaillés
3. TRAVAIL      : Teammates travaillent, communiquent, réclament des tâches
4. SYNTHÈSE     : Lead rassemble les résultats
5. SHUTDOWN     : Lead demande aux teammates de s'arrêter (gracieux)
6. CLEANUP      : Lead nettoie les ressources partagées (vérifie 0 teammates actifs)
```

### Commandes de gestion

| Action | Mode in-process | Mode split panes |
|---|---|---|
| Voir les teammates | Shift+Up/Down | Voir tous les panneaux |
| Messager un teammate | Sélectionner + taper | Cliquer dans le panneau |
| Voir la session | Enter sur le teammate | Cliquer dans le panneau |
| Interrompre le tour | Escape | Escape dans le panneau |
| Voir la task list | Ctrl+T | Ctrl+T |
| Arrêter un teammate | "Demande à [nom] de s'arrêter" | Idem |
| Broadcast | "broadcast: [message]" | Idem |
| Nettoyer l'équipe | "Nettoie l'équipe" | Idem |

---

## Troubleshooting

### Teammates non visibles

- En mode in-process, les teammates tournent peut-être sans être visibles.
  `Shift+Down` pour cycler.
- Vérifier que la tâche justifie une équipe — Claude décide en fonction de la
  complexité.
- En mode split panes, vérifier que tmux est installé : `which tmux`.

### Trop de prompts de permission

Les demandes de permission des teammates remontent au lead. Pré-approuver les
opérations courantes dans les permissions avant de spawner.

### Teammates qui s'arrêtent sur erreur

Les teammates peuvent s'arrêter après une erreur au lieu de se reprendre.
- Donner des instructions supplémentaires directement au teammate
- Spawner un teammate de remplacement pour continuer

### Le lead s'arrête avant la fin du travail

Le lead peut décider que l'équipe a fini avant que toutes les tâches soient
complètes. Dire au lead de continuer ou d'attendre les teammates.

### Statut des tâches en retard

Les teammates peuvent parfois ne pas marquer une tâche comme terminée, bloquant
les tâches dépendantes. Vérifier manuellement et mettre à jour le statut.

### Sessions tmux orphelines

Si une session tmux persiste après la fin de l'équipe :

```bash
tmux ls
tmux kill-session -t <session-name>
```

---

## Limitations connues

1. **Pas de reprise de session** : `/resume` et `/rewind` ne restaurent pas les
   teammates in-process. Après reprise, le lead peut tenter de messager des
   teammates qui n'existent plus → spawner de nouveaux teammates.
2. **Statut des tâches peut être en retard** : vérifier manuellement si bloqué.
3. **Shutdown lent** : les teammates finissent leur requête en cours avant de
   s'arrêter.
4. **Une équipe par session** : nettoyer l'équipe actuelle avant d'en créer une
   nouvelle.
5. **Pas d'imbrication (permanent, par design)** : les teammates ne peuvent
   pas spawner d'autres teammates. Seul le lead gère l'équipe. Confirmé dans
   la documentation officielle et l'issue GitHub #32731 — ce n'est pas un bug,
   c'est une contrainte d'architecture. **Workaround ulk** : utiliser une
   hiérarchie de subagents (Task tool) plutôt que des teams imbriquées —
   ex. Bruce (lead) → Blackemperor (subagent) → [subagents de Blackemperor].
6. **Lead fixe** : impossible de changer le lead ou de promouvoir un teammate.
7. **Permissions héritées au spawn** : tous les teammates héritent des permissions
   du lead. Modifiable individuellement après le spawn.
8. **Split panes** : nécessite tmux ou iTerm2. Non supporté dans VS Code terminal,
   Windows Terminal, ou Ghostty.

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
| Ignorer le mode Delegate | Lead implémente au lieu de coordonner | Activer Delegate pour les orchestrateurs |
