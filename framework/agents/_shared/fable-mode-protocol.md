# Protocole Fable Mode — discipline d'exécution étagée

> Ce fichier définit comment les agents ulk exploitent la skill externe
> **`fable-mode`** (mrtooher/fable-mode, MIT — registry, installée via
> `ulk skills update`). Source : https://github.com/mrtooher/fable-mode
>
> ⚠️ Sans rapport avec le modèle *Fable 5* ni avec le *Fast mode* (`/fast`).
> Ici « fable » = le nom de la skill de discipline d'exécution.

---

## Qu'est-ce que Fable Mode ?

Une skill qui **impose une discipline procédurale** sur les tâches complexes. Elle
ne change pas la capacité de raisonnement du modèle (la cohérence sur les tâches
longues vit dans les poids, pas dans un prompt) — elle **renforce** quatre
réflexes que le modèle néglige sous pression :

1. **Plan étagé écrit** (*stage mapping*) — numéroter les étapes **avant**
   d'exécuter. Chaque étape produit **un** artefact vérifiable. Le plan est un
   document vivant : on le met à jour quand une info nouvelle apparaît.
2. **Délégation parallèle** (*si le runtime le permet*) — lancer en parallèle les
   étapes indépendantes via sous-agents. Délégation **peu profonde** : un niveau
   par défaut, pas de nested au-delà.
3. **Vérification failable** — chaque étape a une condition de passage **tangible**
   (*« le test passe » · « le fichier existe » · « la source a été lue »*), jamais
   « je l'ai relu et ça a l'air bon ». Un modèle saute la vérification qu'il
   prétend faire lui-même.
4. **Auto-critique sceptique** — relire sa propre sortie comme un lecteur hostile,
   chasser les vraies faiblesses, les corriger ou les signaler. Règle
   *« confirmer puis signaler »* : **un flag non vérifié est lui-même une erreur**
   (une alerte levée faute de preuve, pas faute de défaut, envoie l'utilisateur
   enquêter sur un faux problème).

### Garde-fous

- **Seuil des 3 warnings** : accumuler les avertissements mineurs ; au 3ᵉ, tout
  remonter avant de continuer.
- **Remplacements de chaîne ancrés** sur des limites de mot (éviter la corruption).
- **Signaler** une tâche réellement hors de portée du modèle plutôt que produire
  une erreur plausible.

### Quand l'activer / ne pas l'activer

| Activer | Ne pas activer |
|---------|----------------|
| Tâche sur **plusieurs fichiers / sources / sessions** | Tâche simple, une passe, une réponse évidente |
| Audit, refonte, portage, pipeline overnight | Fix isolé, lint, reformatage, status |
| Travail délégable à des sous-agents | Réponse conversationnelle courte |

> Sur une tâche triviale, l'étagement gaspille l'effort et enterre la réponse.

---

## Les 3 variantes

| Skill | Exécution | Usage ulk |
|-------|-----------|-----------|
| `fable-mode` | **inline** sur le modèle courant (typiquement Opus) | discipline en place dans la session de l'orchestrateur |
| `fable-sonnet` | sous-agent épinglé **Sonnet** | travail volumineux délégué, équilibre coût/raisonnement |
| `fable-haiku` | sous-agent épinglé **Haiku** | travail à fort volume, sensible au coût |

> ⚠️ Le pinning de modèle est porté **par la skill** (sous-agent dédié) — ne pas
> utiliser `CLAUDE_CODE_SUBAGENT_MODEL` pour l'imiter (voir `model-policy.md`).

---

## Coexistence avec l'outillage ulk existant

Fable Mode est la **version skill, portable et légère** d'une discipline déjà
incarnée par plusieurs briques ulk. Il ne les remplace pas — il l'embarque dans
les sessions où aucune de ces briques n'est invoquée :

- **Dynamic Workflows** (`dynamic-workflows-protocol.md`) — même esprit
  (décomposer → déléguer → vérifier de façon adversariale → converger) mais
  orchestré **nativement par le harness** sur des centaines de sous-agents.
  Fable Mode est l'équivalent **in-prompt**, sans coût d'orchestration.
- **verify (65)** / `verify-protocol.md` — la vérification failable spec↔code,
  scorée. Fable Mode généralise le réflexe « check tangible » à toute étape.
- **benjamin (64)** — l'auto-critique sceptique poussée jusqu'au devil's advocate.
- **Standard Banner de bruce (25)** — les 4 vérifs livrable (scope / complétude /
  cohérence / aval) sont l'auto-critique appliquée aux sorties de sous-agents.

Règle : si un Dynamic Workflow ou `verify` est déjà en jeu, **ne pas** doubler
avec `fable-mode` — la discipline est déjà là.

---

## Câblage par agent

| Agent | Quand il invoque Fable Mode |
|-------|------------------------------|
| **bruce (25)** | Avant un cycle multi-phases lourd (Start complet, audit + fix enchaînés). Le plan étagé alimente sa décomposition ; la vérif failable renforce le Standard Banner. |
| **obiwan (61)** | Modes `audit` / `roadmap` / `llm-integration` (multi-sources) : plan étagé des axes, vérif tangible des claims chiffrés (jamais de chiffre sans baseline), auto-critique avant livrable. **Pas** en mode `advise` (réponse courte). |
| **blackemperor (18)** | Tout mode multi-agents (audit / legacy / release / ship) : étager les phases, déléguer les audits indépendants, vérifier chaque retour. |
| **thor (74)** | Pipeline overnight non supervisé : le plan étagé + la vérif failable à chaque étape sont la garantie qu'un run sans humain ne dérive pas. `fable-sonnet`/`fable-haiku` pour les sous-étapes volumineuses. |
| **loki (75)** | Exploration overnight multi-sources → cartes backlog : étager l'exploration, vérifier que chaque finding est sourcé (pas de flag non vérifié). |

> Les autres agents peuvent l'invoquer ponctuellement (Claude Code auto-découvre
> les skills globales), mais ces cinq orchestrateurs sont les porteurs canoniques :
> ce sont eux qui mènent le travail *multi-fichiers / multi-sources / multi-sessions*
> pour lequel la skill est conçue.

---

## Installation

Registry ulk (pas vendoré, pas de flag `--with-X`) :

```bash
ulk skills update                                   # récupère les 3 variantes déclarées
# ou ponctuellement :
npx skills add mrtooher/fable-mode --skill fable-mode
npx skills add mrtooher/fable-mode --skill fable-sonnet
npx skills add mrtooher/fable-mode --skill fable-haiku
```

Déclaré dans `framework/skills-sources.json` (slugs `fable-mode`, `fable-sonnet`,
`fable-haiku`). Lister : `ulk skills list`.
