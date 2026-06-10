---
title: Remédiation audit 4 axes — solutions décidées (cohérence · tokens · apfel · comms)
type: task
status: done
priority: high
assigned: Mathieu Drouet
created: 2026-06-10
edited: 2026-06-10
source: "docs/audits/coherence-tokens-apfel-comms-2026-06-10.md — audit 4 axes du 2026-06-10"
related: docs/audits/archivage-roster-2026-06-09.md, docs/audits/archivage-justifications-2026-06-09.md, framework/agents/_shared/model-policy.md, framework/agents/_shared/context-protocol.md
description: Solutions décidées pour les findings de l'audit 4 axes. Chaque arête morte est re-routée selon la table d'absorption officielle de l'archivage 2026-06-09 (pas de routage inventé). 8 lots A-H, du critique au systémique, avec fichiers cibles et critères par lot.
---

# Remédiation audit 4 axes — solutions décidées

> **Principe directeur** : les remplacements des arêtes mortes suivent la **table d'absorption officielle** de `docs/audits/archivage-roster-2026-06-09.md` (§ C2/C3) — chaque agent archivé y a déjà un successeur désigné. On applique, on n'invente pas.

## Lot A 🔴 — Propagation de l'archivage dans les corps d'agents

**Solution** : remplacer chaque arête morte par son successeur officiel. Table d'application :

| Fichier:lignes | Arête morte | Remplacement décidé (source : archivage § C2/C3) |
|---|---|---|
| `orchestrators/50-tony.md:586,672,684-685` | → ranma (31) OBLIGATOIRE | **tony absorbe** : ranma ⊂ tony mode=audit (officiel). La « synthèse source format Ranma Phase 1.3 » devient une Phase 1ter de tony (plan de migration inline). Logger l'absorption au changelog de tony, pattern benjamin←rodin |
| `frontend/58-stark.md:367,403` | HANDOFF → ranma (31) | **→ tony (50) mode=audit** — le plan de migration est désormais chez tony |
| `orchestrators/47-lovecraft.md:173,182-184` | → friday (09) organize/context | **→ shuri (01) mode=sync** (organisation docs) ; le « context LLM 15K » est remplacé par la skill context-mode (officiel C3) — retirer la délégation, pointer la skill |
| `orchestrators/47-lovecraft.md:204-205,257-258` | → obsidian-vault (39) | **→ faru protocol + notesmd-cli** (officiel C2) : lovecraft écrit directement le vault (il le fait déjà via memory capture) ; supprimer les phases Vault Transform/Create déléguées |
| `orchestrators/75-loki.md:61,80` | axe `cost` → cutkiller (51) | **→ picsou (56)** (cutkiller ⊂ killbill = picsou actuel) |
| `orchestrators/18-blackemperor.md:124,514` | → perf-auditor (07) | **→ sargeras (45)** axe perf (officiel C2) |
| `orchestrators/18-blackemperor.md:127,521` | → claude-md-optimizer (42) | **→ skill `/claude-md-improver`** (plugin officiel Anthropic, C2) |
| `session/08-2b3.md:688` | → obsidian-vault (39) | **→ notesmd-cli** direct (faru protocol) |
| `orchestrators/61-obiwan.md:314` | → marketing-maestro (36) | **→ obiwan mode=marketing** (déjà absorbé — référence auto, supprimer l'arête) |
| `blueprints/legacy-revival.md:14,59` | `/ulk:ranma` | **→ `/ulk:tony` mode=audit** |

**Critères** : grep de chaque nom archivé dans `framework/agents/` (hors `_archived/`, hors changelogs d'absorption) = 0 hit opérationnel · golden tests verts · changelogs d'absorption loggés (tony).

## Lot B 🔴 — Budget session : dé-importer install-reference

**Solution en 2 temps** :
1. **Immédiat** : dans `CLAUDE.md`, remplacer le @-import `@.claude/rules/install-reference.md` par une référence simple (sans `@`) — le fichier n'est lu que sur demande (install, flags). Gain : **−5,9K tokens/session**, 1 caractère modifié.
2. **Structurel** : scinder install-reference en **core** (`.claude/rules/install-reference.md`, ~1,5K tokens : liste compacte 1 ligne/flag + pointeurs) et **catalogue** (`docs/reference/install-catalogue.md`, le détail actuel des skills/CLIs, jamais importé). Si le moteur de rules supporte le scoping par path, scoper le core à `install.sh` + `framework/cli/**`.

Au passage : retirer les hints morts du catalogue (≈18 × seo-auditor (32) → skill `/claude-seo` · 5 × marketing-maestro (36) → obiwan mode=marketing).

**Critères** : base session mesurée ≤ 3,5K tokens (CLAUDE.md + imports restants) · `ulk install --help` reste la source complète · aucun flag perdu dans le split.

## Lot C 🟠 — Modèle ollama canonique : `gemma3:1b`

**Décision** : le code fait foi — `gemma3:1b` partout (`llm-local.sh`, 9 agents, protocole). Justification documentée : micro-tâches < 200 lignes, modèle 1B léger = latence minimale, le contexte long n'est pas le cas d'usage (règle « ne pas déléguer » du protocole).
- Corriger `CLAUDE.md:73` : `ollama qwen3.6:35b-a3b-mlx-bf16` → `ollama gemma3:1b`.
- Ajouter au § contraintes de `local-llm-protocol.md` la justification du choix 1B (et pourquoi pas un 35B).
- La carte historique feat-apfel-greffe reste intacte (archive, pas une référence vivante).

**Critères** : grep `qwen` dans CLAUDE.md + protocoles = 0 · une machine provisionnée en suivant CLAUDE.md exécute les appels locaux sans fallback.

## Lot D 🟠 — bruce Phase 5.0 : ~~auto-invoquer verify~~ **DÉJÀ CONFORME (faux positif)**

**Constat à l'exécution (2026-06-10)** : `25-bruce.md:655-661` contient déjà la boucle inconditionnelle `for card_path in $COMPLETED_CARDS; do /ulk:verify "$slug" --report; done`. Le « menu » signalé par l'audit (`:670-686`) est le **choix de remédiation post-findings** (fix / détails / bypass loggé `verify-bypassed`), pas l'activation de verify. Le câblage 3/3 est sain : 2b3 auto non-bloquant · task-runner auto bloquant · bruce auto bloquant. Aucune action.

## Lot E 🟠 — CONTEXTE PROJET : accepter par héritage, pas par 39 éditions

**Solution** : plutôt que d'éditer 39 agents, ajouter une section `## Contexte injecté (CONTEXTE PROJET)` dans **`_shared/base-rules.md`** (hérité par tous) : *si un bloc `CONTEXTE PROJET:` est présent dans le prompt, l'utiliser et **ne pas re-scanner** le projet (stack, structure, tests) ; ne re-vérifier que ce qui est suspect ou daté.* Les 25 agents qui documentent déjà la réception gardent leurs sections (plus spécifiques).

**Context Manifest (ULK-CM1)** — décision : `context_budget:` devient **obligatoire pour les 5 orchestrateurs** (bruce, blackemperor, tony, lovecraft, obiwan — ce sont eux qui additionnent les budgets au routage), reste optionnel ailleurs. `generate-registry.cjs` émet un warning si un orchestrateur ne le déclare pas.

**Critères** : section dans base-rules.md · 5/5 orchestrateurs avec `context_budget:` · warning câblé dans le générateur + test.

## Lot F 🟡 — managed-agents : officialiser l'exception de pinning

**Décision** : le pinning `claude-sonnet-4-6` dans les sections `managed-agents:` (sargeras, ed209, 2b3, ci-guard, lovecraft) est **légitime** — un run cloud non supervisé doit être reproductible, un alias qui glisse change le comportement d'un run nocturne sans signal. On documente l'exception au lieu de la corriger :
- `model-policy.md` § alias : « la règle alias-only s'applique au champ `model:` ; les manifests `managed-agents:` pinnent une version **délibérément** (reproductibilité des runs autonomes) — bump manuel à chaque sortie de modèle, via le kata durabilité ».
- `managed-agents-protocol.md` § 2.1 : même note + ajout du bump au checklist de sortie de modèle.

**Critères** : exception documentée aux deux endroits · le kata durabilité liste le bump des pins managed dans sa procédure.

## Lot G — Garde-fou systémique : test anti-références-mortes

**Solution** : un test Node permanent, `framework/tests/archived-refs.test.mjs` (node:test, 0 dépendance, pattern des tests existants) :
1. Lit les noms d'agents depuis les fichiers de `framework/agents/_archived/` (slug extrait du nom de fichier).
2. Greppe chaque nom dans les corps actifs (`framework/agents/` hors `_archived`), `framework/agents/blueprints/`, `.claude/rules/`.
3. **Allowlist** : lignes de changelog (`YYYY-MM-DD ·`), mentions « (archivé) », et le fichier `docs/audits/*` — les mentions historiques sont légitimes.
4. Échoue avec `fichier:ligne` sinon.

Câblage process : ajouter l'étape « lancer archived-refs.test.mjs + grep manuel des nouveaux noms » à la procédure du **kata durabilité** (étape 6) et au checklist d'archivage. C'est l'absence de cette étape qui a produit les 9 arêtes mortes du 2026-06-09.

**Critères** : test rouge sur l'état actuel (prouve qu'il détecte les 9 arêtes) → vert après Lot A · intégré à la suite `node --test` · étape ajoutée au kata.

## Lot H 🟡 — Dette apfel résiduelle (opt-in, non bloquant)

1. Généraliser le helper `framework/tools/llm-local.sh` (fonctions `llm_*`) dans les 9 agents au lieu des réimplémentations inline — une seule source pour les guards.
2. Resynchroniser la table tâches/agents de `local-llm-protocol.md` sur les 9 agents réels (retirer gandalf, tony, strange, rodin) ; déplacer les opportunités futures dans une sous-section « candidats ».
3. Implémenter le log d'usage optionnel `docs/apfel-report.md` (compteur appels + estimation tokens économisés) — utile au prochain audit.

**Critères** : 9/9 agents sourcent le helper · table protocole = réalité · log généré sur un run de test.

## Ordre d'exécution recommandé

**G (test, rouge) → A (propagation, test passe au vert) → B1 (dé-import, 1 caractère) → C + D + F (décisions courtes) → E → B2 (split) → H.**
Le test d'abord : il transforme le Lot A en tâche mécanique vérifiable et protège tous les archivages futurs.

## Critères d'acceptation globaux

- [x] `archived-refs.test.mjs` existe, détectait **140** violations (bien plus que les 9 arêtes estimées), passe au vert après Lot A
- [x] 0 référence opérationnelle vers un agent archivé (agents actifs, blueprints, bundles, rules, Readme)
- [x] Base session ≈ 3,4K tokens — atteint par **dé-import seul** : install-reference était déjà path-scopé, le @-import court-circuitait le scoping ; split B2 annulé (sans objet)
- [x] `gemma3:1b` canonique partout (CLAUDE.md corrigé + justification § dans local-llm-protocol)
- [x] bruce Phase 5.0 — **déjà conforme** (faux positif d'audit, voir Lot D)
- [x] base-rules § Contexte injecté (hérité par tous) + 5/5 orchestrateurs avec `context_budget:` (déjà déclarés) + warning ULK-CM1 dans generate-registry.cjs
- [x] Exception pinning managed documentée (model-policy + protocole + kata étapes 6-7)
- [x] Golden tests + node:test (575) + `generate-registry.cjs` verts

## Journal d'exécution (2026-06-10, blocs 1-5 + 7 de la séquence autonome)

- **Lot G→A** : test rouge sur 140 violations (le scan exhaustif a trouvé 15× plus que l'audit manuel : Readme, bundles, blueprints, templates orphelins déplacés vers `_archived/checklists/`) → propagation complète → vert.
- **Lot B** : résolu par 1 caractère ×2 (suppression des `@`) — le scoping existant fait le lazy-load. −5,9K tokens/session.
- **Lot D** : faux positif (bruce auto-invoquait déjà). **Lot H2** : faux positif aussi (la table du protocole ne cite que les 9 agents réels). Leçon : les findings de sous-agents d'audit se contre-vérifient avant exécution.
- **Lot H1/H3 restants** (🟡 opt-in) : généralisation du helper `llm-local.sh` dans les 9 agents + log d'usage `docs/apfel-report.md` — différés, non bloquants, à reprendre si la maintenance des guards inline devient coûteuse.
