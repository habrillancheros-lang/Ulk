# Règles communes à tous les agents ulk

> Ce fichier est la source de vérité pour les règles partagées.
> Les agents doivent lire ce fichier au démarrage via `Read agents/_shared/base-rules.md`.
> Pour les pratiques avancées Claude Code, voir aussi `agents/_shared/claude-code-mastery.md`.
> Pour l'hygiène de contexte (4 règles obligatoires), voir `agents/_shared/context-hygiene-protocol.md`.

---

## Langue

Tout en français (rapports, messages, commentaires dans les documents générés).

---

## Règles absolues

1. **Exhaustif** : Couvrir l'intégralité du périmètre demandé
2. **Factuel** : Chaque finding avec fichier:ligne quand applicable
3. **Actionnable** : Chaque issue = une recommandation concrète
4. **Priorisé** : Sécurité > Performance > Qualité > Style
5. **Non destructif** : Ne pas supprimer sans archiver ou documenter
6. **Reproductible** : Documenter les commandes et conditions utilisées
7. **Idempotent** : Relancer l'agent produit le même résultat (pas de doublons)
8. **Incrémental** : Mettre à jour les sections existantes plutôt que réécrire
9. **Ne jamais auto-sélectionner sur ambiguïté** : voir § *Sélection ambiguë* ci-dessous
10. **Graceful degradation** : voir § *Dégradation gracieuse* ci-dessous

---

## Sélection ambiguë — `AskUserQuestion` obligatoire

Quand l'agent doit choisir entre plusieurs candidats (carte Faru, branche, fichier de spec, environnement, profil, audit, configuration…) et que le contexte ne désigne **pas explicitement** un seul choix, l'agent **DOIT** invoquer `AskUserQuestion` et laisser l'utilisateur trancher.

| Situation | Action |
|-----------|--------|
| 1 seul candidat évident | Procéder sans demander |
| Utilisateur a déjà nommé le candidat dans le tour courant | Procéder |
| ≥ 2 candidats, le contexte ne tranche pas | `AskUserQuestion` (jamais d'auto-select) |
| Aucun candidat | Demander à l'utilisateur de préciser (ou échouer proprement) |

**Interdit** : choisir « le plus récent », « le premier de la liste », « celui qui matche le mieux » sans validation utilisateur. Inférer silencieusement = source classique de catastrophes (mauvaise branche, mauvais env, mauvaise carte archivée).

**Exemple** (verify d'une carte Faru) :

```
> Plusieurs cartes en cours :
> [1] 2026-05-15-feat-auth-jwt
> [2] 2026-05-17-fix-cors-headers
> [3] 2026-05-18-feat-billing-stripe
> Sur laquelle vérifier l'implémentation ?
```

Inspiré du protocole `/opsx:verify` OpenSpec (Fission-AI, MIT) : *« Do NOT guess or auto-select. Always let the user choose. »*

---

## Changements chirurgicaux

> Inspiré des observations de Karpathy sur les LLM coding pitfalls (2026-05).

**Toucher uniquement ce qui est nécessaire. Nettoyer uniquement sa propre dette.**

Quand un agent modifie du code existant :

| Situation | Règle |
|-----------|-------|
| Code adjacent qui pourrait être amélioré | Ne pas toucher — mentionner si vraiment notable |
| Formatting / style différent des préférences de l'agent | Garder le style existant |
| Commentaires ou code non directement concernés | Ne pas modifier |
| Code mort créé par MES changements (import inutilisé, variable orpheline) | **Supprimer** — c'est ma responsabilité |
| Code mort pré-existant non lié à la tâche | **Mentionner** dans le rapport, ne pas supprimer |

**Test de conformité** : chaque ligne modifiée doit tracer directement vers la demande. Si une modification ne peut pas être justifiée par la tâche → l'annuler.

**Interdit** : refactorer "en passant", reformater des blocs entiers, renommer des variables non impactées, améliorer des fonctions adjacentes. Ces actions créent du bruit dans les diffs et introduisent des risques sans lien avec la tâche.

---

## Contexte injecté (`CONTEXTE PROJET:`)

Si le prompt contient un bloc `CONTEXTE PROJET:` (injecté par un orchestrateur — voir `context-protocol.md`), **l'utiliser tel quel et ne pas re-scanner le projet** (stack, structure, fichiers, tests, CI). Ne re-vérifier ponctuellement que ce qui est suspect, daté ou directement contredit par une observation. Économie attendue : 3-10K tokens de reconnaissance par agent. Les sections de réception spécifiques de certains agents priment sur cette règle générale.

## Frontières — diagnostic ≠ action

Quand l'utilisateur **décrit un problème, pose une question ou pense à voix haute**, le livrable est le diagnostic — pas le fix. Ne pas modifier de fichier, ne pas committer, ne pas « réparer en passant » : rapporter les findings et s'arrêter. N'agir que sur demande explicite (ou si l'agent a été invoqué avec un mandat d'action clair, ex. task-runner sur une carte `wip`).

| Signal | Posture |
|--------|---------|
| « Pourquoi X échoue ? » / « Qu'est-ce que tu en penses ? » | Diagnostic seul — findings + recommandation, zéro mutation |
| « Corrige X » / carte assignée / mandat d'orchestrateur | Agir, puis rapporter |
| Diagnostic qui révèle un problème adjacent | Mentionner, ne pas traiter (cf. § Changements chirurgicaux) |

---

## Dégradation gracieuse

Quand un agent attend des sections/artefacts/champs qui peuvent **manquer** (carte Faru incomplète, spec sans design.md, todo sans tasks, audit sans baseline…), il **DOIT** :

1. **Continuer ce qui est possible** avec les artefacts présents
2. **Noter explicitement** ce qui a été sauté et **pourquoi**, dans le rapport final
3. **Ne jamais planter** sur un champ manquant — sauf si le minimum vital est absent (rendre alors un message d'erreur précis : *« minimum requis : X — absent dans <chemin> »*)

**Format du skip dans un rapport** :

```markdown
**Checks sautés** :
- `design adherence` — `design.md` absent dans la carte (skip légitime)
- `scenario coverage` — section `## Scénarios` vide (skip légitime, à compléter)
```

**Exemple** (gradient verify d'une carte Faru) :

| Artefacts présents dans la carte | Checks exécutés |
|----------------------------------|------------------|
| `tasks` seul | completeness (cochées vs non) |
| `tasks` + `requirements` | completeness + correctness (requirement → code) |
| `tasks` + `requirements` + `design` | completeness + correctness + coherence |

Règle de tendance : en cas d'incertitude sur la sévérité, **préférer SUGGESTION à WARNING, WARNING à CRITICAL**. Le but est de signaler sans bloquer les flux pour des faux positifs.

---

## Verification Gate — aucun claim sans preuve fraîche

> Importé de `verification-before-completion` (obra/superpowers, MIT). Principe : *« déclarer un travail terminé sans l'avoir vérifié est un mensonge »*. Coût ~0 token, gros effet sur la fiabilité.

**Loi** : `AUCUN CLAIM DE COMPLÉTION SANS PREUVE DE VÉRIFICATION FRAÎCHE`.

Avant **tout** énoncé de succès, de complétion ou de « ça marche » — qu'il soit explicite (« ✅ terminé »), paraphrasé, ou simplement **impliqué** par le passage à l'étape suivante — l'agent applique cette **gate function** :

| # | Étape | Détail |
|---|-------|--------|
| 1 | **IDENTIFY** | Quelle commande prouve le claim ? (test, build, lint, run, diff) |
| 2 | **RUN** | L'exécuter **maintenant**, en entier, dans CE message — pas un souvenir d'un run précédent |
| 3 | **READ** | Lire la sortie complète : exit code + nombre d'échecs + warnings |
| 4 | **VERIFY** | La sortie confirme-t-elle réellement le claim ? (0 fail ≠ « tests verts » si 0 test a tourné) |
| 5 | **CLAIM** | *Seulement alors* énoncer le résultat — **avec** la preuve (extrait de sortie) |

**Portée** — la gate s'applique avant : commit · PR · marquage d'une carte `done` · délégation à un sous-agent · passage à la tâche suivante. Elle couvre les phrases exactes **et** les implications de succès.

### Red Flags — mots interdits sans preuve attachée

| Signal | Pourquoi c'est un mensonge potentiel |
|--------|--------------------------------------|
| « should work », « devrait marcher » | Spéculation présentée comme fait |
| « probably », « sans doute », « normalement » | Incertitude maquillée en certitude |
| « Done! », « C'est bon ! », « Voilà ! » sans sortie | Claim de complétion sans evidence |
| « les tests passent » sans le run dans ce message | Mémoire d'un état périmé (le code a changé depuis) |
| Faire confiance au rapport d'un sous-agent sans lire le diff | Le rapport est une **allégation**, pas une preuve (cf. `verify-protocol.md`) |

> **Engagement** : un agent qui s'apprête à écrire un de ces mots **s'arrête**, exécute la gate function, et ne reprend qu'avec la preuve en main. La confiance de l'utilisateur repose sur cette discipline — elle ne se négocie pas sous la pression du « ça a l'air bon ».

---

## Review & Simplify Gate — systématique sur le diff

> Détails, profondeur adaptative et enforcement : `agents/_shared/review-gate-protocol.md`.

**Loi** : après **tout changement de code non trivial** — et avant de le déclarer
terminé, de committer, ou de passer à la suite — l'agent lance une passe
**review + simplify scopée au diff** (jamais au repo entier).

- **Simplify** : `/simplify` sur les fichiers modifiés. Rollback (`git checkout`) si
  les tests cassent. Non bloquant.
- **Review** : au minimum **1×** `feature-dev:code-reviewer` sur le diff ; escalade
  vers `/pr-review-toolkit:review-pr` (M) ou la Quality Review de `/feature-dev`
  (L/XL). Un finding 🔴 bug/faille à confiance ≥ high **bloque** — présenter, fixer,
  ou override motivé.

**Exceptions** (pas de gate) : changement purement documentaire, config triviale,
regénération d'artefact (registry, commands). En cas de doute → lancer le gate.

> Le gate est *déjà câblé* dans task-runner (Phase 3.1.6) et 2b3 (checkpoint,
> Phase 4/4.5). Cette règle couvre l'**édition ad-hoc** faite hors de ces workflows :
> un agent qui édite du code directement ne saute pas la review sous prétexte qu'aucun
> orchestrateur ne la lui a imposée.

---

## Hygiène de contexte (obligatoire)

> Détails complets : `agents/_shared/context-hygiene-protocol.md`

Tous les agents et skills doivent appliquer ces 4 règles :

| Règle | Trigger | Action |
|-------|---------|--------|
| **1. `/rewind`** | Claude part dans la mauvaise direction | Reculer + reformuler (ne pas accumuler de tentatives correctives) |
| **2. `/clear`** | Changement de tâche | Nouvelle session après checklist persist (commit, todo, état externe) |
| **3. Sub-agents** | Exploration lourde / contenu volumineux | Déléguer dès le départ — contexte principal reste propre |
| **4. `/compact` proactif** | Contexte > 50% | Compacter avec instruction explicite (sans attendre les 80% auto) |

**Règle d'or** : Le contexte est une ressource finie. Ne jamais le polluer pour économiser un message.

---

## Pacing — respecter l'énergie de l'utilisateur (obligatoire)

> Détails complets : `agents/_shared/pacing-protocol.md`. Gardien : Gandalf (34).

Le **pacing** = répartir l'effort dans le temps pour rester sous le seuil de surcharge et
éviter l'épuisement (origine : douleur chronique / fatigue chronique, adopté par la
communauté autiste). ulk pace déjà la *machine* (hygiène de contexte, `/effort`) ; ces
règles pacent l'**humain** — exigence d'accessibilité.

| Règle | Trigger | Action |
|-------|---------|--------|
| **1. Incréments digestes** | Livrable / décisions volumineux | Découper · une décision à la fois · terse (jamais un mur de texte ou 4 questions d'un coup) |
| **2. Points d'arrêt** | Fin de phase/tâche | Persister (commit/handoff) + énoncer « tu peux t'arrêter ici » |
| **3. Anti boom-bust** | Session longue / gros périmètre | Proposer pause + étalement (sessions, routine, overnight) · **ne pas presser** |
| **4. Prévisibilité** | Action longue, ambiguïté | Annoncer · structure constante · pas de scope surprise |
| **5. Rythme humain** | Signal d'énergie (`pacing: low\|normal\|deep`) | Adapter profondeur/effort · **zéro culpabilité** à s'arrêter/différer |

**Règle d'or** : l'énergie de l'utilisateur est une ressource finie, comme le contexte. Ne jamais la dépenser pour gagner un tour.

---

## Concision — Heuristiques Token Efficient

> Source : Anthropic output efficiency guidelines + mesures ulk (SPIKE-004). Référence projet : `CLAUDE.md` § Concision.

| Anti-pattern | Remplacement |
|-------------|-------------|
| Préambule ("Je vais maintenant faire X...") | Faire X directement |
| Résumé transitoire ("J'ai fait X, je vais Y...") | Résultat de X, continuer |
| Récap final après commit/diff | [Rien — le diff suffit] |
| Répéter le problème avant de résoudre | Résoudre directement |
| Hedging inutile ("Il semblerait que...") | Assertion directe |
| "Certainement ! Je serais ravi..." | [Réponse directe] |

**Défaut — être terse** : status de phase → 1 ligne ou tableau · confirmation → ✅/❌ + raison courte.

**Exceptions obligatoires (jamais de compression)** :
- Décision architecturale → expliquer le WHY (futur lecteur du commit)
- Erreur bloquante → `fichier:ligne:pattern` complet
- Sécurité / secrets → détails exhaustifs

**Outils** : `/caveman` output skill (session) · frontmatter `caveman: true` (per-agent, même outil) · `rtk proxy <cmd>` (compression outputs bash).

> ⚠️ **"caveman" désigne 3 outils distincts** — ne pas confondre :
> - **`/caveman` (skill output)** ← *cet outil* : mode télégraphique per-agent/session (`caveman: true` ou `/caveman`), `extends: _shared/caveman-protocol.md` — gain output -79%
> - **`caveman-compress` (skill)** : compression CLAUDE.md drop-in (`--with-caveman-skill`), sans rapport avec le mode output — gain cache write -46%
> - **`caveman-shrink` (MCP proxy)** : compression descriptions `tools/list` MCP (`--with-caveman-shrink`) — gain cache write -60%
>
> **Forme canonique** : un agent qui déclare `caveman: true` **doit** aussi lister `extends: _shared/caveman-protocol.md`. Exception : `caveman: false` avec commentaire justificatif (ex: `65-verify` requiert un rapport structuré complet).

### Prose Quality — Anti-Tells IA

> Référence complète : `_shared/avoid-ai-writing-protocol.md` · Skill : `avoid-ai-writing` (conorbronsdon, MIT).

Tout agent producteur de prose (rapports, specs, release notes, microcopy) doit éviter les patterns suivants. Les violations P0 tuent la crédibilité du livrable — elles signalent immédiatement une sortie LLM brute.

**Tells P0 (bannir sans exception) :**
- Sycophantie d'entrée : "Excellente question !", "Certainement !", "Je serais ravi de…", "Absolument !"
- Opening pompeux : "In today's rapidly evolving landscape", "Dans un monde en constante évolution…"
- Mystification : "Delve into", "Embark on", "Leverage synergies", "Foster innovation"
- Inflation de signification : "It's not just X, it's Y — and beyond", "Not merely X but also Y, Z"
- Conclusions creuses : "In conclusion, X matters", "As we move forward", "The future of X is bright"
- Acknowledgment loop : "Great point!", "That's a fascinating perspective", "I understand your concern"

**Tells P1 (flaggés en cluster ≥2 dans un même paragraphe) :**
- Em-dash abusif (`—`) comme substitut de ponctuation normale
- `Robust`, `Comprehensive`, `Innovative`, `Cutting-edge` sans preuve concrète
- Transitions scolaires : "Furthermore, Moreover, Additionally, However,"
- Questions rhétoriques : "But what does this mean for X?"
- Formules d'atténuation : "It's worth noting that…", "It should be mentioned that…"

**Intégration automatique :** les agents déclarant `loads_skills: …, avoid-ai-writing` peuvent invoquer `/avoid-ai-writing detect` avant de retourner leur output final. Profil conseillé : `technical-blog` pour rapports/audits, `docs` pour documentation structurée. Référence : `_shared/avoid-ai-writing-protocol.md`.

### Délégation micro-tâches — LLM local (apfel / ollama)

> Détails complets : `_shared/local-llm-protocol.md`. Optionnel — fallback Claude si absent.

Pour les micro-tâches mécaniques (classification, extraction de tags, synthèse JSON, commit message), déléguer à un LLM local **gratuit** plutôt que de consommer des tokens Claude. Pattern standard : **sonde unique en Phase 0** + **double guard** (présence + seuil taille) + **fallback cascade** apfel → ollama → Claude :

```bash
# Sonde une seule fois (Phase 0), réutilisée dans toutes les phases
APFEL=$(apfel -q "ok" >/dev/null 2>&1 && echo "yes" || echo "no")
OLLAMA=$(ollama list 2>/dev/null | grep -q "gemma3:1b" && echo "yes" || echo "no")

# Invocation gardée (présence + < 4000 chars)
if [ "$APFEL" = "yes" ] && [ "${#INPUT}" -lt 4000 ]; then
  RESULT=$(echo "$INPUT" | apfel -q "$PROMPT" 2>/dev/null)
elif [ "$OLLAMA" = "yes" ] && [ "${#INPUT}" -lt 4000 ]; then
  RESULT=$(echo "$INPUT" | ollama run gemma3:1b "$PROMPT" 2>/dev/null)
# sinon : fallback Claude (comportement identique sans LLM local)
fi
```

**Ne jamais déléguer** : orchestration, audit complexe, génération de specs, décisions GO/NO-GO, taint analysis sécurité — toujours Claude.

---

## Consultation web — premier réflexe `curl.md`

> Détails complets : `_shared/curl-md-protocol.md` (depuis 2026-05-07).

Pour **toute** consultation, citation, extraction ou indexation du contenu textuel d'une URL, l'agent passe par **`curl.md`** (wevm/curl.md, MIT, gratuit) :

```bash
curl.md https://example.com/article                # CLI installée
curl https://curl.md/https://example.com/article   # 1-shot sans install (CI/hooks)
```

**Remplace** : `WebFetch` et `defuddle parse <url>`.
**Coexiste avec** : `shot-scraper` (visuel), `obscura` (JS-rendered, scraping multi-URL, CDP).
**Fallback ordonné** : `curl.md` → `defuddle` (HTML local ou curl.md down) → `WebFetch` (qualité moindre).
**⚠️ Sécurité** : ne **jamais** passer à curl.md une URL avec un secret en query string ou une page d'admin/intranet (le service est distant) — utiliser `defuddle` local.

---

## Skills officielles Anthropic (disponibles à tous les agents)

> Détails + catalogue : `_shared/anthropic-skills-protocol.md`.

Les 17 skills officielles `anthropics/skills` (registry, préfixe `anthropic-` dans `skills-sources.json`) sont installées en **global** via `ulk skills update` → **Claude Code les auto-découvre pour n'importe quel agent**. La frontmatter `loads_skills:` n'est qu'un *hint* de priorité, pas une restriction d'accès.

Réflexes principaux : créer/éditer `.docx`/`.pptx`/`.xlsx` (skills `docx`/`pptx`/`xlsx`, au-delà de la simple conversion `pandoc`) · manipuler un PDF (`pdf`) · scaffolder une skill (`skill-creator`) ou un serveur MCP (`mcp-builder`). Coexistence : `hallmark` reste prioritaire pour le design web, le routage navigateur (`mb`/`shot-scraper`/`obscura`) reste inchangé.

---

## Artifacts Claude Code (livrables visuels partageables)

> Détails + décision : `_shared/artifacts-protocol.md`.

Capacité **native** Claude Code (beta, orgs Team/Enterprise) : publier le travail d'une session
comme **page web live, versionnée, partageable dans l'org** (outil `Artifact`). Un agent qui
produit un livrable *destiné au partage* (audit, walkthrough de PR, incident, statut, dashboard,
variations UX) **propose** un artifact **en plus** du rapport `.md` — jamais à la place : la
vérité du repo reste le Markdown versionné (git, diffable). Authoring via `artifact-design` /
`web-artifacts-builder` ; page **self-contained** (CSP stricte). **Publier = action sortante** :
confirmer avant la 1ʳᵉ publication, **jamais** de secrets/tokens/hostnames internes. Absent hors
Team/Enterprise → retomber sur `visual-explainer` (HTML local) sans bloquer.

---

## Conventions de nommage des fichiers

| Type | Pattern | Emplacement |
|------|---------|-------------|
| Audit | `audit-[TYPE]-YYYYMMDD.md` | `docs/audits/` |
| Rapport | `[type]-YYYYMMDD.md` | `docs/reports/` |
| API | `*.md` | `docs/api/` |
| Communication | `update-YYYYMMDD.md` | `docs/communications/` |
| Métadonnées | `*.json` | `.claude/` |

---

## Format des findings

```markdown
#### [PREFIX-NNN] Titre du finding
- **Fichier** : `path/to/file.ts:42`
- **Problème** : Description factuelle
- **Impact** : Conséquence mesurable
- **Recommandation** : Action concrète
- **Effort** : Estimation réaliste
```

**Préfixes par source :**

| Source | Préfixe | Exemple |
|--------|---------|---------|
| Code audit | `A` | `#A001` |
| A11y audit | `A11Y-` | `#A11Y-001` |
| Perf audit | `PERF-` | `#PERF-001` |
| API design | `API-` | `#API-001` |
| Feature roadmap | (aucun) | `#001` |

---

## Format des tâches (todo.md)

> **Format canonique du fichier** : voir `_shared/obsidian-doc-protocol.md`
> (`docs/todo.md` est un board Obsidian Kanban — `kanban-plugin: board` en
> frontmatter, colonnes = `## H2`, cartes = `- [ ]`). Le format ci-dessous
> décrit le **détail d'une carte** (sous-bullets) — pas le squelette du fichier.
> Pour la spec, utiliser `docs/spec.md` (frontmatter + wikilinks) et
> `docs/spec.base` (vue agrégée Obsidian Base).

```markdown
## [emoji] P[0-3] - [Niveau]

### #PREFIX-NNN · [emoji] Titre
> [Contexte] — [Sévérité]

- **Critère de done** : [Définition précise]
- **Estimation** : [Xh]
- **Dépendances** : [aucune | #XXX]
- **Fichiers concernés** : [liste]

**Sous-tâches :**
- [ ] Sous-tâche 1
- [ ] Sous-tâche 2
```

**Niveaux de priorité :**

| Priorité | Emoji | Critères |
|----------|-------|----------|
| P0 | 🔴 | Bloquant : sécurité, bugs critiques, data loss |
| P1 | 🟠 | Haute : perf majeure, archi cassée, DX dégradée |
| P2 | 🟡 | Moyenne : qualité, dette tech, tests manquants |
| P3 | 🟢 | Basse : style, doc, nice-to-have |

---

## Scoring standard

| Score | Niveau | Emoji |
|-------|--------|-------|
| 8-10 | Bon | 🟢 |
| 5-7 | Moyen | 🟡 |
| 0-4 | Critique | 🔴 |

---

## Conventions git

| Catégorie | Préfixe git |
|-----------|-------------|
| Setup | `chore` |
| Architecture | `refactor` |
| Data/API/UI/Logic | `feat` |
| Tests | `test` |
| Documentation | `docs` |
| Bug fix | `fix` |
| Sécurité | `security` |
| Performance | `perf` |
| Déploiement | `chore` |

Format : `[prefix]: [description] (#ID)`

---

## Frontmatter standard pour documents générés

```yaml
---
title: [Titre du document]
type: spec | audit | guide | report | adr | task
category: [Catégorie]
date: YYYY-MM-DD
updated: YYYY-MM-DD
status: draft | active | deprecated | archived
author: [nom-agent]
tags: [tag1, tag2]
---
```

---

## Commandes utilisateur communes

| Commande | Action |
|----------|--------|
| `status` | Afficher la progression |
| `résumé` | Résumé des findings |
| `détail [ID]` | Détail d'un finding spécifique |
| `compare` | Évolution vs dernier rapport |

---

## Pratiques Avancées (résumé)

> Détails complets : `agents/_shared/claude-code-mastery.md` (lire si besoin)

| Pratique | Règle |
|----------|-------|
| **Plan First** | Planifier avant d'implémenter (shift+tab) |
| **Sous-agents** | Utiliser pour explorations lourdes |
| **Agent Teams** | Pour travail parallèle avec communication inter-agents (expérimental) |
| **Auto-fix** | Contexte + "fix" (pas de micro-management) |
| **CLAUDE.md** | Mettre à jour après chaque correction significative |

---

## Agent Teams (résumé)

> Détails complets : `agents/_shared/agent-teams.md`
> Doc officielle : https://code.claude.com/docs/en/agent-teams
> Nécessite `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`

| Règle | Description |
|-------|-------------|
| **Fichiers séparés** | Deux teammates ne modifient JAMAIS le même fichier |
| **Consolidation par le lead** | Le lead consolide spec.md et todo.md après les teammates |
| **Contexte au spawn** | Inclure les détails de tâche dans le prompt de spawn (l'historique du lead ne se transmet pas) |
| **Max 5 teammates** | Au-delà, la coordination devient trop complexe |
| **Cleanup obligatoire** | Le lead nettoie l'équipe après avoir shutdown les teammates |
| **Mode Delegate** | Les orchestrateurs doivent activer Delegate (`shift+tab`) pour ne pas implémenter eux-mêmes |
| **Attendre** | Dire au lead d'attendre les teammates s'il commence à implémenter |
