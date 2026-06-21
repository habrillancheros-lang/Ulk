# Protocole Dynamic Workflows

> Ce fichier définit comment les agents ulk exploitent les **Dynamic Workflows**
> de Claude Code pour les chantiers trop gros pour une seule passe.
> Basé sur l'annonce officielle Anthropic (2026-05-28, sortie avec Opus 4.8) :
> https://claude.com/blog/introducing-dynamic-workflows-in-claude-code
>
> Prérequis : **Claude Code ≥ 2.1.154** (CLI, app desktop, ou extension VS Code).

---

## Qu'est-ce qu'un Dynamic Workflow ?

Un agent IA classique travaille en une passe : une demande → une réponse. Ça
marche pour un bug isolé, mais sature dès que le chantier est énorme (auditer
tout un dépôt, porter un langage sur des milliers de fichiers). La passe unique
oublie des choses en route.

Les Dynamic Workflows cassent ce plafond : Claude **écrit lui-même un script**
qui découpe le travail en sous-tâches et lance des dizaines — voire des
centaines — de sous-agents **en parallèle**. Chaque résultat est **vérifié de
façon adversariale** avant d'être réintégré à la conversation principale.

Point clé : **la coordination se passe en dehors de la conversation**. Le plan
ne dérive pas même quand la tâche est gigantesque, contrairement à une session
unique qui sature sa fenêtre de contexte.

### Vérification adversariale

Des agents attaquent le problème sous des angles indépendants ; d'autres tentent
activement de **démolir** ce que les premiers ont trouvé. La boucle tourne
jusqu'à **convergence** des réponses — ce qui élimine les conclusions plausibles
mais fausses. (Même esprit que le panel de **harvey (73)** ou le plan adversarial
de **thor (74)**, mais orchestré nativement par le harness.)

### Reprise sur interruption

La progression est **sauvegardée au fil de l'eau**. Si un job est interrompu, il
repart où il en était dans la même session — pas de redémarrage à zéro.

### Garde-fous (limites dures du harness)

| Limite | Valeur |
|--------|--------|
| Agents en parallèle | **16 max** simultanés |
| Agents au total par run | **1000 max** |

---

## Activation

Deux façons de déclencher un workflow.

### 1. Explicite (aucun réglage requis)

Demander directement à Claude : *« crée un workflow pour faire X »*. La **première
fois** qu'un workflow se déclenche, Claude Code montre ce qu'il s'apprête à lancer
et **demande confirmation** avant de partir.

### 2. Automatique — mode `ultracode`

Activer le réglage **`ultracode`** depuis le menu `/effort` en cours de session.
Il pousse le raisonnement au niveau **`xhigh`** et laisse Claude **décider seul**
quand sortir un workflow pour les tâches qui le méritent.

> ⚠️ Compatibilité hygiène de contexte ulk : `ultracode` se règle via `/effort`,
> qui s'ajuste **par prompt** — il ne change ni le modèle ni les serveurs MCP,
> donc il **n'invalide pas le préfixe de cache** (Règle 5, voir
> `context-hygiene-protocol.md`). Pas de conflit avec le session lock.

### Disponibilité par plan

| Plan | Disponibilité |
|------|---------------|
| Pro | Dispo — **activer à la main** dans `/config` |
| Max / Team / Enterprise | Présent **d'office** |

---

## Quand l'utiliser (et quand s'abstenir)

✅ **Bon usage** — chantiers trop gros pour une seule session :
- Audit de sécurité / chasse aux bugs sur un **dépôt entier** (fouille parallèle
  puis revérification indépendante de chaque trouvaille).
- Grosses **migrations** : changement de framework, portage d'un langage vers un
  autre sur des milliers de fichiers.
- Détection de **code mort** que l'analyse statique classique laisse passer
  (cas d'usage Klarna).
- Reconstruction d'une API à partir de milliers de fichiers.

❌ **Surdimensionné** — préférer une passe simple, des subagents, ou Agent Teams :
- Bug isolé, fix mécanique, tâche ciblée à résultat unique.
- Tout ce qui tient confortablement dans une fenêtre de contexte.

### Référence — portage de Bun (Anthropic)

Portage de **Bun de Zig vers Rust** : 11 jours entre le premier commit et la
fusion, des centaines d'agents en parallèle, **deux relecteurs par fichier**,
**> 750 000 lignes** de Rust réécrites.

---

## Coût — ⚠️ avertissement officiel

Anthropic prévient noir sur blanc : un Dynamic Workflow **consomme nettement plus
de tokens** qu'une session classique (des centaines d'agents en parallèle).

**Conseil officiel** : commencer sur une **tâche bien cadrée** pour mesurer la
consommation avant de lâcher l'outil sur un gros morceau.

Cadrage côté ulk :
- Réserver aux chantiers que les subagents/Agent Teams ne couvrent pas (volume,
  besoin de vérification adversariale, > fenêtre de contexte).
- Surveiller le coût via **picsou (56)** après un run lourd.
- Pour un audit ponctuel scoré sans l'artillerie, **sargeras (45)** ou
  **ed209 (52)** restent moins coûteux.

---

## Positionnement dans la hiérarchie de parallélisme ulk

| | Subagents | Agent Teams | Dynamic Workflows |
|---|---|---|---|
| **Échelle** | quelques agents | poignée de teammates | dizaines→**centaines** (16 //, 1000 total) |
| **Coordination** | parent gère tout | liste partagée entre teammates | **script hors conversation**, auto-planifié |
| **Vérification** | rapport au parent | discussion entre pairs | **adversariale jusqu'à convergence** |
| **Reprise** | non | non | **oui** (progression sauvegardée) |
| **Activation** | `use subagents` | `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1` | « crée un workflow… » / `ultracode` |
| **Coût** | bas | élevé | **très élevé** |
| **Meilleur pour** | exploration ciblée | collaboration multi-perspectives | chantier massif (dépôt entier, migration) |

Voir aussi : `claude-code-mastery.md` §7c · `agent-teams.md` · `model-policy.md`
(champ `effort:`) · `context-hygiene-protocol.md` (Règle 5).

> **Échange par fichiers (token economy)** : les `agent()` d'un Workflow qui s'échangent
> des briefs, diffs ou rapports volumineux **doivent** passer par `subagent-handoff-protocol.md`
> (workspace `.ulk/handoff/`, scripts `task-brief.sh` / `review-package.sh`) — le diff ne
> transite jamais par le contexte du contrôleur. Modèle obligatoire à chaque `agent()`
> (cf. `model-policy.md` § *Dispatch de sous-agent*).
