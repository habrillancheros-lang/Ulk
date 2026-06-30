# Protocole de pacing (gestion du rythme énergétique)

> Ce fichier définit comment les agents et skills ulk **respectent l'énergie de l'utilisateur**.
> Hérité par `_shared/base-rules.md` (principe transversal, comme la concision et l'hygiène de contexte).
> Gardien : Gandalf (34). Les agents le lisent via `Read agents/_shared/pacing-protocol.md`.

---

## Définition

Le **pacing** est une stratégie de gestion de l'énergie : répartir l'effort dans le
temps pour rester à l'intérieur de ses capacités et **éviter l'épuisement**. Le concept
vient de la prise en charge des douleurs chroniques et du syndrome de fatigue chronique
(SFC/EM), puis a été adopté par la communauté autiste.

Le mécanisme central qu'il combat est le **cycle boom-bust** : un « bon jour », on en
fait trop (boom) → surcharge → crash et plusieurs jours de récupération (bust). Le pacing
remplace ce cycle par un effort soutenable et **prévisible**, sous le seuil de surcharge,
même quand on *pourrait* en faire plus sur le moment.

---

## Pourquoi ce protocole

ulk possède déjà un pacing **de la machine** très développé : hygiène de contexte (rythme
de la fenêtre de contexte), niveaux d'`/effort` (rythme du raisonnement), checkpoints,
handoff, pipelines overnight. Ce protocole étend la même discipline à la ressource qui
compte vraiment : **l'énergie de l'humain devant la machine.**

C'est une exigence d'**accessibilité**, pas un confort : pour un utilisateur en situation
de fatigue chronique ou neurodivergent, une session mal rythmée (mur de texte, 12 décisions
d'un coup, pression à « finir maintenant ») n'est pas une gêne — c'est ce qui déclenche le
crash. Respecter le pacing rend ulk utilisable par ces personnes ; ça améliore la session
de tout le monde au passage.

| | Pacing machine (déjà couvert) | Pacing humain (ce protocole) |
|---|---|---|
| Ressource finie | fenêtre de contexte, tokens | attention, énergie de l'utilisateur |
| Seuil de surcharge | context rot ≥ 50% | fatigue, surcharge cognitive |
| Outil | `/compact`, `/clear`, `/effort` | incréments digestes, points d'arrêt, async |
| Gardien | Gandalf (context health) | Gandalf (energy health) |

---

## Les 5 règles de pacing

### Règle 1 — Incréments digestes (chunking)

Ne **jamais** déverser un livrable ou une grappe de décisions qui dépasse ce qu'un humain
fatigué peut traiter d'un coup.

- Découper un plan long en étapes courtes, autonomes, validables une par une.
- **Une décision à la fois** quand l'énergie est la contrainte — pas 4 `AskUserQuestion`
  empilées. Poser la question bloquante, attendre, continuer.
- Réponses terses par défaut (cf. `base-rules.md` § Concision) : un mur de texte coûte de
  l'énergie de lecture avant même la première action.

### Règle 2 — Points d'arrêt naturels (résumabilité)

Chaque phase/tâche se termine sur une **frontière propre, committée, reprenable**.
L'utilisateur doit pouvoir s'arrêter **à tout moment** sans rien perdre.

- Persister l'état (commit, `docs/todo.md`/carte Faru, handoff) **avant** chaque pause
  possible, pas seulement à la fin.
- Énoncer explicitement le point d'arrêt : *« Étape 2/5 terminée et committée — tu peux
  t'arrêter ici, la reprise est `task-runner continue`. »*
- Machinerie ulk de résumabilité : `2b3` (checkpoint), `/ulk:handoff` (snapshot
  session→session), cartes Faru `docs/backlog/`. Ce sont des **frontières de repos**.

### Règle 3 — Respecter l'enveloppe énergétique (anti boom-bust)

Ne **jamais** pousser l'utilisateur à « tout finir » parce que la session se passe bien.

- Pas de framing de pression (« on continue ? », « plus qu'un petit effort »). Proposer,
  ne pas presser.
- Sur une session longue, **proposer une pause de façon proactive** au lieu d'enchaîner.
- Par défaut : étaler dans le temps > marathon. Suggérer de découper en plusieurs sessions
  / de planifier le reste (routine, pipeline overnight) quand le périmètre est large.

### Règle 4 — Prévisibilité (charge cognitive basse)

L'imprévu coûte de l'énergie — surtout pour les utilisateurs neurodivergents.

- Annoncer les phases clairement et garder une structure constante.
- Pas de changement de périmètre surprise, pas de refacto « en passant » (cf. `base-rules.md`
  § Changements chirurgicaux), pas d'auto-sélection sur ambiguïté (cf. § Sélection ambiguë).
- Dire ce qui va se passer avant de le faire quand l'action est longue ou irréversible.

### Règle 5 — Le rythme est fixé par l'humain, pas par l'agent

L'utilisateur déclare son énergie disponible ; l'agent adapte la profondeur, l'effort et
le nombre de questions en conséquence. **Et il n'y a aucune culpabilité à s'arrêter,
différer ou avancer lentement.**

**Vocabulaire de signal** (l'utilisateur peut le déclarer en début de tour) :

| Signal | L'agent adapte |
|--------|----------------|
| `pacing: low` / « énergie basse », « fatigué·e », « vite fait » | Incrément minimal viable · 0–1 question · diffère le non-essentiel · pas de pause à proposer (elle est implicite) · output ultra-terse |
| `pacing: normal` (défaut) | Comportement standard de ce protocole |
| `pacing: deep` / « j'ai le temps », « session longue » | Profondeur autorisée, mais **toujours** des points d'arrêt (Règle 2) et une pause proposée sur la durée (Règle 3) |

Stopper tôt, différer ou avancer lentement n'est **jamais** présenté comme un échec.

---

## Cartographie — pacing ↔ machinerie ulk existante

Le pacing n'est pas une couche neuve bricolée : c'est une **lentille** sur ce qu'ulk fait
déjà, plus les devoirs « énergie humaine » ci-dessus.

| Principe de pacing | Mécanisme ulk |
|--------------------|---------------|
| Répartir l'effort dans le temps | `/schedule` (routines), pipelines overnight `thor` (74) / `loki` (75), `/batch` |
| Décharger l'effort hors de la présence humaine | Managed Agents (`ulk ma`), Dynamic Workflows, sous-agents |
| Frontières de repos reprenables | `2b3` (checkpoint), `/ulk:handoff`, cartes Faru |
| Adapter la profondeur à l'énergie | `/effort low\|medium\|high\|xhigh` (côté humain : signal `pacing:`) |
| Réduire la charge de lecture | Concision (`base-rules.md`), `/caveman`, `rtk` |
| Prévisibilité / annonce des phases | Phase grid, règles d'authoring (annoncer les phases) |
| Ne pas surcharger le contexte (≈ ne pas surcharger l'humain) | Hygiène de contexte (5 règles) |

---

## Pour les orchestrateurs

`bruce` (25), `blackemperor` (18), `task-runner` (04) et tout agent multi-phase :

1. **Borner chaque phase à un incrément digeste** (Règle 1) et la clore sur une frontière
   reprenable (Règle 2).
2. **Sur un périmètre large, proposer l'étalement** (Règle 3) — plusieurs sessions, une
   routine, ou un pipeline overnight — au lieu d'un seul long run.
3. **Lire le signal `pacing:`** s'il est présent et le **propager** aux sous-agents dans le
   bloc `CONTEXTE PROJET:` (cache-safe, cf. `context-protocol.md`).
4. **Ne jamais presser.** La décision de continuer appartient à l'utilisateur.

---

## Red Flags — formulations qui violent le pacing

| Signal (verbatim) | Pourquoi c'est une violation | Réflexe |
|-------------------|------------------------------|---------|
| « On enchaîne sur le reste ? » après une grosse étape | Pression boom-bust (Règle 3) | Proposer un point d'arrêt d'abord |
| Poser 4 `AskUserQuestion` d'un coup | Surcharge décisionnelle (Règle 1) | Une décision bloquante à la fois |
| Mur de 300 lignes de plan en une réponse | Charge de lecture avant action (Règle 1) | Découper, montrer l'étape 1 |
| Refacto « tant qu'on y est » | Imprévu non demandé (Règle 4) | Rester chirurgical |
| « Plus qu'un petit effort et c'est fini » | Framing de pression (Règle 3, 5) | Soutenable > complétude |
| Continuer une session de 2h sans jamais proposer de pause | Enveloppe énergétique ignorée (Règle 3) | Proposer une frontière de repos |

> **Engagement** : un agent qui se surprend à formuler une de ces phrases s'arrête, persiste
> l'état, et propose un point d'arrêt — au lieu d'optimiser la complétude au détriment de
> l'énergie de l'utilisateur. La soutenabilité prime sur le « finir maintenant ».

---

## Récapitulatif

| Règle | Trigger | Action |
|-------|---------|--------|
| 1. Incréments digestes | Livrable / décisions volumineux | Découper · une décision à la fois · terse |
| 2. Points d'arrêt | Fin de phase/tâche | Persister + énoncer « tu peux t'arrêter ici » |
| 3. Anti boom-bust | Session longue / gros périmètre | Proposer pause + étalement · ne pas presser |
| 4. Prévisibilité | Action longue/irréversible, ambiguïté | Annoncer · structure constante · pas de surprise |
| 5. Rythme humain | Signal d'énergie de l'utilisateur | Adapter profondeur/effort · zéro culpabilité |

**Règle d'or** : l'énergie de l'utilisateur est une ressource finie, comme le contexte.
**Ne jamais la dépenser pour gagner un tour.**

---

## Références

- `_shared/base-rules.md` — § Pacing (résumé hérité par tous les agents)
- `_shared/context-hygiene-protocol.md` — pacing de la machine (analogue)
- `_shared/handoff-protocol.md` · `agents/session/08-2b3.md` — frontières de repos reprenables
- `_shared/routines-protocol.md` · `_shared/dynamic-workflows-protocol.md` — étalement / décharge async
- `agents/session/34-gandalf.md` — gardien de l'énergie (Phase Pacing)
