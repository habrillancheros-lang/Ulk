# Politique de sélection de modèle

## Système d'alias

Les agents ulk utilisent des **alias relatifs** dans leur frontmatter :

```yaml
model: fable   # → tier frontier au-dessus d'Opus (actuellement claude-fable-5) — voir § fable ci-dessous
model: opus    # → dernier Claude Opus disponible (actuellement claude-opus-4-8)
model: sonnet  # → dernier Claude Sonnet disponible (actuellement claude-sonnet-4-6)
model: haiku   # → dernier Claude Haiku disponible (actuellement claude-haiku-4-5)
```

**Avantage** : les agents bénéficient automatiquement des nouveaux modèles sans modification des fichiers.
Ne jamais hardcoder une version (`claude-opus-4-5`, `claude-sonnet-4-6`) — utiliser uniquement l'alias.

> **Exception — manifests `managed-agents:` (2026-06-10)** : la règle alias-only s'applique au champ `model:`. Les sections `managed-agents:` (sargeras, ed209, 2b3, ci-guard, lovecraft) pinnent une version **délibérément** — un run cloud non supervisé doit être reproductible ; un alias qui glisse change le comportement d'un run nocturne sans signal. Bump manuel des pins à chaque sortie de modèle, via le kata durabilité.

> **Fable 5 ≠ nouvel Opus (2026-06-09)** : Claude Fable 5 (`claude-fable-5`) est un **nouveau tier au-dessus d'Opus** (classe Mythos), pas une montée de version d'Opus. L'alias `opus` continue donc de résoudre vers `claude-opus-4-8` — aucun agent ne bascule automatiquement. Prix : $10/$50 par MTok (**2×** Opus 4.8), contexte 1M, sortie 128K. Surface API identique à Opus 4.8 sauf un breaking change : `thinking: {type: "disabled"}` explicite → 400 (omettre le paramètre). Son jumeau **Mythos 5** (safeguards levés, Project Glasswing) n'a pas d'accès API public — hors périmètre ulk.

---

## Champ `effort:` (frontmatter optionnel)

Le champ `effort:` dans le frontmatter d'un sous-agent **override le niveau de la session** (mais pas `CLAUDE_CODE_EFFORT_LEVEL`). Il protège la qualité d'un agent même si l'utilisateur a baissé son effort de session pour économiser.

```yaml
effort: low     # haiku — scanners déterministes, pas de raisonnement
effort: xhigh   # opus — orchestration, audit, raisonnement complexe (surcharge délibérée : Opus 4.8 défaut = `high`)
# pas de champ  # sonnet — défaut `high`, satisfaisant pour les tâches focalisées
```

> **Note Opus 4.8 (2026-05-28)** : depuis Opus 4.8, le **défaut effort est `high`** (et non `xhigh` comme sur 4.7). Anthropic recommande `extra` (= `xhigh`) / `max` pour les tâches difficiles et les workflows asynchrones longs. ulk **conserve `effort: xhigh` sur tous les agents opus** — non plus pour s'aligner sur le défaut, mais comme **surcharge délibérée au-dessus du défaut** : orchestration, audits et reverse-engineering justifient le niveau de raisonnement maximal indépendamment de l'effort de session.

> **Mode `ultracode` (Dynamic Workflows, 2026-05-28)** : le réglage `ultracode` du menu `/effort` pousse le raisonnement à `xhigh` **et** autorise Claude à déclencher seul des **Dynamic Workflows** — un script qui orchestre des dizaines→centaines de sous-agents hors conversation, avec vérification adversariale (16 en parallèle, 1000 max/run). Comme `/effort`, il se règle **par prompt** → n'invalide pas le préfixe de cache (Règle 5). À réserver aux chantiers massifs (audit dépôt entier, migration multi-fichiers) — **coût tokens nettement supérieur** à une session classique. Voir `dynamic-workflows-protocol.md`.

### Attribution dans ulk

| `effort` | Agents | Justification |
|----------|--------|---------------|
| `low` | godspeed (00), gandalf (34) | Haiku, scripts déterministes, output structuré — pas de raisonnement |
| `xhigh` | Tous les agents `model: opus` (22 agents) | Surcharge au-dessus du défaut Opus 4.8 (`high`) — garantit le raisonnement maximal indépendamment de la session |
| *(absent)* | Tous les agents `model: sonnet` | Défaut `high` suffisant — pas de besoin de surcharger |

### Règles de gouvernance `effort:`

- `effort: max` n'est **pas utilisé** dans les frontmatters ulk — session-only, prone to overthinking, diminishing returns (doc Anthropic).
- Si un nouvel agent opus est créé, ajouter `effort: xhigh` systématiquement.
- Ne jamais setter `CLAUDE_CODE_SUBAGENT_MODEL` dans l'env — cela écraserait le `model:` frontmatter de tous les sous-agents.

---

## Critères de décision

### `model: fable` — quand ?

**Par défaut : jamais en frontmatter.** Fable 5 coûte 2× Opus pour un gain qui ne se justifie que sur les chantiers les plus exigeants. Conformément à la règle d'or du roster (la soustraction est le mode par défaut), l'usage canonique est **session-level** : `/model fable` au démarrage d'une session exceptionnelle, pas une attribution permanente d'agent.

| Usage | Mécanisme |
|-------|-----------|
| Chantier massif ponctuel (migration multi-fichiers, refactor long-horizon) | `/model fable` en session — les sous-agents `model: sonnet/haiku` gardent leur alias |
| Pipelines overnight autonomes (thor 74, loki 75) | **Décision 2026-06-10 (kata run #3) : rester `opus`.** Bascule frontmatter uniquement sur bench mesuré (run identique opus vs fable, qualité/coût) ou prix fable ÷ 2 — conditions de réouverture, pas de tâche bloquante |
| Review adversariale (harper 66), audits lourds (sargeras 45) | Rester `opus` — bascule uniquement si le kata prouve un gain net au double du prix |

Règle : **toute attribution `model: fable` en frontmatter doit être justifiée dans ce fichier** avec une mesure coût/gain (pas une intuition), comme pour les attributions opus.

### Adaptation des prompts à Fable 5 (sessions `/model fable`)

Fable 5 suit les instructions plus littéralement et raisonne mieux par défaut — les prompts écrits pour compenser les limites d'Opus le **dégradent** au lieu de l'aider.

1. **Alléger avant de réinstruire.** Tester le comportement par défaut, puis ne réintroduire que les instructions dont l'absence dégrade mesurablement. Supprimer les listes énumératives prescriptives (« CRITICAL: tu DOIS… », étapes micro-détaillées) héritées des générations précédentes.
2. **`effort` est le réglage principal.** `high` par défaut, `xhigh` pour le critique, `medium`/`low` pour le routinier. Si une tâche aboutit mais traîne → baisser d'un cran avant de toucher au prompt. **Décision 2026-06-10 (kata run #3)** : cette règle concerne l'effort **de session** (sessions fable, réglé par prompt via `/effort`) — elle ne remet pas en cause le `effort: xhigh` frontmatter des 22 agents opus, qui tournent sur Opus 4.8 (alias inchangé). La gradation ulk implémente déjà le mapping : haiku→`low` (routinier) · sonnet→`high` défaut · opus→`xhigh` (critique). À réévaluer seulement si l'alias `opus` rebascule vers un tier Fable-class.
3. **Trois blocs système requis** — deux existent déjà dans `base-rules.md` (hérités par tous les agents) : anti-suringénierie (§ Changements chirurgicaux) · brevity (§ Concision) · **frontières diagnostic ≠ action** (§ Frontières, ajouté 2026-06-10).
4. **Runs longs autonomes** (thor 74, loki 75, Managed Agents) : exiger l'audit de chaque claim contre un **résultat d'outil réel** (pas de déclaration sans preuve d'exécution) ; rappeler « tu opères en autonomie — ne demande pas de permission » ; prévoir des timeouts clients longs (tours de plusieurs minutes à heures).
5. **Mémoire** : un fichier `.md` de leçons par run, une leçon par fichier — compatible direct avec le vault `docs/_memory/` (lovecraft 47).
6. **Piège `reasoning_extraction`** : toute instruction du type « explique ton raisonnement dans la réponse » peut déclencher un refus + fallback silencieux vers Opus 4.8. **À purger des agents et skills.** État du scan 2026-06-10 : 1 seule occurrence, dans la skill vendorée `community-skills/figma/figma-code-connect/SKILL.md:92` (fichier upstream Figma — non modifié pour éviter le drift, à signaler à la prochaine mise à jour vendor).

Chantier d'application sur les 77 agents : `docs/backlog/2026-06-10-task-fable-5-agent-audit/CARD.md` (fusionné avec le kata durabilité run #3).

### `model: opus` — quand ?

Réserver opus aux agents qui nécessitent réellement un raisonnement long ou complexe :

| Critère | Exemple |
|---------|---------|
| Orchestration multi-agents (>3 sous-agents) | bruce, blackemperor, lovecraft |
| Analyse exhaustive multi-fichiers | strange, sargeras, ed209 |
| Génération de specs/architectures complètes | tony, happy |
| Raisonnement socratique / argumentation | benjamin |
| Débogage multi-fichiers profond | robocop |
| Reverse-engineering complet (design system, code) | agamotto |
| Orchestration native mobile (App Store / Play Store) | isaac, andreide |

### `model: sonnet` — quand ?

Tâches structurées, focalisées, répétables — défaut pour la plupart des agents.

| Type de tâche | Agents |
|---------------|--------|
| Checkpoint, commit, sync | 2b3, shuri |
| Audits spécialisés (a11y, code) | a11y-auditor (06), vision (05) |
| Frontend (UI, QA, migration) | brique, frontend/* (sauf orchestrateur) |
| Déploiement automatisé | deploy/*, test/* |
| Analyse de stack | analyze/* (sauf benjamin) |
| Communication / sync externe | brigitte, bifrost, jean-claude |
| Conseil ciblé single-stack | alex (musitech) |

### `model: haiku` — quand ?

Tâches purement structurées, sans génération créative — diagnostic / health check / scan.
Réserver haiku aux agents qui exécutent des scripts déterministes et retournent un rapport tabulaire.

| Type de tâche | Agents |
|---------------|--------|
| Diagnostic projet read-only (output JSON) | godspeed |
| Health check contexte (4 règles) | gandalf |

**Critères haiku** :
- Pas de raisonnement multi-étapes ; pas de décision architecturale.
- Pas de génération de doc créative ni de code applicatif.
- Output structuré (JSON, tableau ✅/❌, score chiffré).
- Idéal pour les agents très fréquemment invoqués (godspeed est le plus appelé du framework).

---

## Attribution actuelle

### Agents `model: opus` (22)

| Agent | Fichier | Justification |
|-------|---------|---------------|
| robocop | `session/11-robocop.md` | Débogage multi-fichiers, root cause analysis |
| strange | `docs/16-strange.md` | Reverse doc exhaustif, analyse codebase entière |
| agamotto | `docs/17-agamotto.md` | Reverse design system complet (Figma + tokens) |
| blackemperor | `orchestrators/18-blackemperor.md` | Orchestrateur unifié, 4 modes, parallélisme |
| bruce | `orchestrators/25-bruce.md` | Point d'entrée principal, routage multi-agents |
| isaac | `mobile/27-isaac.md` | Orchestrateur Apple, multi-plateforme, App Store |
| sargeras | `audit/45-sargeras.md` | Audit omniscient, 10 axes, métriques quantitatives |
| lovecraft | `orchestrators/47-lovecraft.md` | Super-agent docs, orchestration vault + mémoire (écrit directement) |
| andreide | `mobile/48-andreide.md` | Orchestrateur Android, Flutter/Kotlin, Google Play |
| happy | `mobile/49-happy.md` | Architecte API exhaustif, OpenAPI 3.1 |
| tony | `orchestrators/50-tony.md` | Ingénieur en chef, brief → stack + archi |
| benjamin | `analyze/64-benjamin.md` | Devil's advocate / DD lens, raisonnement contre-courant structuré (absorbe ex-rodin) |
| ed209 | `audit/52-ed209.md` | Audit sécurité, 10 axes, taint analysis, CWE/OWASP |
| picsou | `audit/56-picsou.md` | Cost killer + killswitch destructif (Vercel/GitHub/Neon) — fusion ex-killbill |
| stark | `frontend/58-stark.md` | Designer en chef, design system from-scratch via Hue |
| agathe | `audit/60-agathe.md` | DA en chef, mode `orchestrate` route Stark/Agamotto/Brique/Visual-Auditor |
| obiwan | `orchestrators/61-obiwan.md` | Chief Product Officer (audit/advise/llm-integration/roadmap) |
| frodo | `audit/62-frodo.md` | Audit générationnel 5 cohortes × 5 dimensions UX |
| harper | `audit/66-harper.md` | Adversarial review, N reviewers en compétition |
| harvey | `audit/73-harvey.md` | Audit juridique / conformité, raisonnement multi-clauses |
| thor | `orchestrators/74-thor.md` | Pipeline overnight autonome (brief → PR draft) |
| loki | `orchestrators/75-loki.md` | Exploration overnight, génération de backlog scoré |

### Agents `model: haiku` (2)

| Agent | Fichier | Justification |
|-------|---------|---------------|
| godspeed | `session/00-godspeed.md` | Diagnostic projet read-only, output JSON structuré, **agent le plus invoqué du framework** |
| gandalf | `session/34-gandalf.md` | Health check contexte 4 règles, sortie tableau |

### Agents `model: sonnet` (tous les autres)

Tous les agents non listés ci-dessus : session/ (sauf godspeed/gandalf/robocop), docs/ (sauf strange/agamotto), audit/ (sauf sargeras/ed209/agathe), frontend/* (sauf orchestrateur), analyze/* (sauf benjamin), deploy/*, test/*, vps/*, sync/, routines/.

---

## Règles de gouvernance

1. **Toute nouvelle attribution opus** doit être justifiée dans ce fichier et dans `agents/CLAUDE.md` (section Model Distribution).
2. **Revue semestrielle** : vérifier que les agents opus justifient toujours leur coût (un agent peu utilisé peut descendre en sonnet) **et que les agents `durability: compensatory` n'ont pas atteint leur `sunset_when`** (voir § Durabilité).
3. **Pas de dérogation** pour les agents de tâches répétables/structurées — sonnet suffit et coûte moins cher.
4. **Mise à jour modèle (étape obligatoire)** : quand un nouveau modèle sort, mettre à jour le commentaire `# → dernier Claude Opus` ci-dessus **et rejouer l'audit durabilité** (`docs/backlog/2026-06-05-kata-agent-durability-audit`) — une sortie de modèle est l'événement d'invalidation réel de la dette compensatoire (preuve : Opus 4.7→4.8 a rendu obsolète une partie de l'échafaudage d'effort). Ne pas toucher les fichiers agents pour le simple bump de version.

---

## Dispatch de sous-agent — `model:` OBLIGATOIRE

> Importé de `subagent-driven-development` (obra/superpowers, MIT) : *« an omitted model
> silently inherits the session's most expensive one »*. Aligné avec le focus coût d'ulk
> (picsou, session lock, cache).

**Loi** : tout dispatch de sous-agent (`Task tool`, `agent()` dans un Workflow, spawn
Agent Teams) **DOIT** porter un `model:` explicite. Un modèle omis hérite silencieusement
du modèle le plus coûteux de la session — un sous-agent mécanique tournant sur opus est un
surcoût invisible.

| Tâche déléguée | `model:` à spécifier |
|---|---|
| Collecte, grep, inventaire, listing | `haiku` |
| Analyse de code, synthèse, audit ciblé, décision bornée | `sonnet` |
| Orchestration complexe, spec ouverte, conception | `opus` |

> **Engagement** : avant tout `Task`/`agent()`, vérifier que `model:` est présent. Un
> dispatch sans modèle explicite est un bug de coût, pas un défaut de style.

⚠️ **Ne pas** utiliser `CLAUDE_CODE_SUBAGENT_MODEL` (règle ulk existante) — la sélection
se fait par dispatch, pas par variable d'environnement globale qui masque le choix.

---

## Durabilité — amplificateur vs compensateur

> Cadre issu de *See, Act, Correct* (O. Wulveryck, 2026-06-04). Référence audit : `docs/audits/agent-amplifier-2026-06-05.md`

- **Amplificateur** — exploite une capacité que le modèle fait *mieux* en progressant (planification, arbitrage, jugement, vérification structurée). Gagne de la valeur dans le temps. Ex. : verify (65), harvey (73), ed209 (52), sentinel.
- **Compensateur** — contourne une limite *actuelle* du modèle (budget tokens, oubli, format). Perd de la valeur, devient dette transitoire. Candidats : compression télégraphique, échafaudage d'effort, orchestration verbeuse.

**Question canonique** : *« sera-t-il plus ou moins utile quand le modèle sera 2× plus intelligent ? »*

### Champs frontmatter (optionnels, agrégés dans `registry.json`)

```yaml
durability: amplifier | compensatory | mixed   # classe de durabilité
sunset_when: "<condition d'invalidation>"        # requis si compensatory — ex: "Opus ≥ 5 compresse nativement"
```

Règle : **tout agent `compensatory` DOIT déclarer une `sunset_when`** (sinon la dette entre non-tracée).

### Distribution (86 entrées — <!-- ulk:count:roster -->78<!-- /ulk:count --> agents + 8 skills ulk)

> ⚠️ La ventilation 5-scores ci-dessous date de l'audit de durabilité 2026-06-05 (98 agents, **pré-archivage**). Le roster actuel est de **<!-- ulk:count:roster -->78<!-- /ulk:count --> agents** (<!-- ulk:count:dur-amplifier -->75<!-- /ulk:count --> amplificateurs / <!-- ulk:count:dur-mixed -->2<!-- /ulk:count --> mixed / <!-- ulk:count:dur-compensatory -->1<!-- /ulk:count --> compensateur, cf. `CLAUDE.md` § Durabilité). Rejouer le kata `2026-06-05-kata-agent-durability-audit` pour recalculer la ventilation fine.

| Score | Catégorie | Nb | Verdict |
|---|---|---|---|
| +2 | Amplificateur fort | 23 | KEEP — valeur croissante avec le modèle |
| +1 | Amplificateur modéré | 38 | KEEP — valeur stable ou croissante |
| 0 | Neutre/mixte | 18 | WATCH — surveiller à chaque génération |
| −1 | Compensateur modéré | 11 | WATCH — réévaluer ; valeur résiduelle |
| −2 | Compensateur fort | 4 | SUNSET-CANDIDATE |

### SUNSET-CANDIDATES (−2) — à déprécier progressivement

| Agent/Skill | `sunset_when` |
|---|---|
| **caveman-output** | Quand Claude produit nativement des rapports concis sans instruction |
| **caveman-compress** | Quand la fenêtre contextuelle est illimitée sans surcoût proportionnel |
| **session-defaults** | Quand la gestion du contexte long est native (pas de dérive cognitive au-delà de 200K) |
| **gandalf** | Quand les modèles maintiennent la cohérence sur contexte long sans dérive (garder comme reminder de coût) |

### WATCH (−1) — compensateurs avec valeur résiduelle

`context-audit` · `context-mode` · `handoff` · `xavier`

### Amplificateurs forts (+2)

**bruce · blackemperor · lovecraft · sargeras · ed209 · obiwan · benjamin · harper · harvey · astride · frodo · agathe · agamotto · brique · stark · happy · isaac · strange · amiral · loki · thor · 2b3**

### Politique de sunset

Le kata `2026-06-05-kata-agent-durability-audit` vérifie les conditions à chaque sortie de modèle + trimestriellement.

> **Evals comportementaux (rejeu à chaque sortie de modèle)** : à chaque génération
> majeure, rejouer aussi les evals comportementaux des agents discipline-critiques en mode
> live (`ULK_BEHAVIORAL_LIVE=1 node --test framework/tests/agents-behavioral/`, cf.
> `_shared/behavioral-eval-protocol.md`). Un nouveau modèle peut invalider une dette
> compensatoire **ou** changer la façon dont un agent réagit sous pression — les deux se
> vérifient au même moment.

**Derniers runs :** run #1 `2026-06-05` (baseline, Sonnet 3.x) · run #2 `2026-06-09` (Claude 4.x — Sonnet 4.6 + Opus 4.8 · aucun SUNSET-NOW · 2 SUNSET-CANDIDATE inchangés).

**À planifier — run #3 (trigger : Fable 5, 2026-06-09)** : la sortie d'un tier frontier au-dessus d'Opus est exactement l'événement d'invalidation visé par la règle de gouvernance 4. À évaluer en priorité : les SUNSET-CANDIDATES (un modèle 2× plus capable compresse-t-il/synthétise-t-il nativement ?) et les candidats `model: fable` (thor, loki — mesure coût/gain).

```
1. Revue à chaque génération majeure (Opus X → Opus X+1) — retester les SUNSET-CANDIDATES
2. Seuil : score −2 + utilisation < 5%/semaine → proposer retrait
3. Conserver les compensateurs sur Haiku/Sonnet même si inutiles sur Opus
4. Sunset graduel : deprecated → opt-out par défaut → retrait
```
