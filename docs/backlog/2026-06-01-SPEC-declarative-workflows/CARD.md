---
title: Spec — Workflows déclaratifs pour orchestration déterministe
type: spec
status: defer
assigned: tony
decision: defer
deferred: 2026-06-09
reopen_when: "≥3 demandes mesurées (via #1 agent-usage-stats) de rejouer un workflow nommé identique que blackemperor (18) ne couvre pas — OU le tool Workflow natif régresse/se ferme"
description: Combler le seul vrai trou technique d'ulk vs LangGraph — bruce orchestre par convention Markdown, sans graphe d'exécution ni retry policy. Spécifier un mini-format de workflow déclaratif (étapes, dépendances, stop, fallback) que bruce exécute de façon prévisible.
created: 2026-06-01
edited: 2026-06-01
links:
  - "[[2026-06-01-milestone-consolidation-maturite]]"
priority: low
effort: L
tags: [ulk, orchestration, workflows, spec, determinism, bruce]
spec: declarative-workflows
---

# Spec — Workflows déclaratifs pour orchestration déterministe

**CONSOLIDATION-5** · [P2] · 🟡 suggestion

Chantier le plus exploratoire de l'epic
[[2026-06-01-milestone-consolidation-maturite]]. **À cadrer en spec avant tout
code** — ne pas réécrire un moteur d'orchestration.

## Pourquoi

C'est la faiblesse réelle d'ulk face aux frameworks à runtime (LangGraph,
CrewAI) : bruce « orchestre » via des conventions Markdown + le Task tool de
Claude Code. Il n'y a **pas** de graphe d'exécution typé, pas de retry policy
programmable, pas de parallélisme garanti, pas de condition de stop déclarée.
C'est de l'orchestration *par prompt*, plus souple mais moins déterministe.

L'objectif n'est pas de devenir LangGraph — c'est de fermer l'écart juste assez
pour les chantiers où la reproductibilité compte (migrations multi-fichiers,
audits dépôt entier), en s'appuyant sur la primitive Dynamic Workflows déjà
disponible (Opus 4.8, Claude Code ≥ 2.1.154).

## Quoi faire (spec, pas implémentation)

### 1. Définir le format

Un mini-format déclaratif (YAML ou frontmatter étendu) décrivant un workflow :

```yaml
workflow: audit-repo-complet
steps:
  - id: scan
    agent: godspeed
    stop_on: error
  - id: audit
    agent: sargeras
    depends_on: [scan]
    retry: { max: 2, backoff: exponential }
  - id: security
    agent: ed209
    depends_on: [scan]        # parallèle à audit
  - id: report
    agent: shuri
    depends_on: [audit, security]
fallback: 2b3                  # checkpoint si interruption
```

### 2. Comparer aux primitives existantes

- Dynamic Workflows (Opus 4.8) : qu'apporte-t-il déjà ? que manque-t-il ?
- blackemperor (18, multi-mode orchestrator) et thor (74, pipeline overnight) :
  recouvrement ? ce format les remplace-t-il ou les nourrit-il ?
- Documenter le **delta** à construire, pas plus.

### 3. Trancher build vs reuse

Décision explicite : implémenter un exécuteur léger côté CLI Go ? s'appuyer
entièrement sur Dynamic Workflows ? format purement documentaire interprété par
bruce ? La spec doit recommander une option avec ses tradeoffs.

## Critères d'acceptation (de la spec)

- [ ] Format déclaratif spécifié avec exemples (étapes, dépendances, retry, stop, fallback)
- [ ] Comparaison documentée vs Dynamic Workflows / blackemperor / thor
- [ ] Recommandation build vs reuse argumentée (tradeoffs)
- [ ] Périmètre d'implémentation chiffré (peut sortir de l'epic si trop lourd)
- [ ] Décision : go / no-go / defer — notée dans le CARD

## Notes

Sévérité 🟡 délibérée : c'est le chantier au plus fort risque de
sur-ingénierie. La souplesse Markdown d'ulk est un *choix*, pas un défaut. Ne
fermer l'écart que si la spec prouve un besoin réel mesuré — sinon, defer.

## Décision (2026-06-09 · Tony, mode audit)

**DEFER** — spec complète dans [`SPEC.md`](./SPEC.md).

Le tool `Workflow` natif (Opus 4.8, CC ≥ 2.1.154) couvre **10/13 capacités** du
format YAML proposé (étapes, depends_on, parallel+barrière, retry, stop, fallback,
schémas, isolation worktree, budget, reprise) et en dépasse une (vérification
adversariale). Le delta réel = **~2,5 capacités cosmétiques** (registre versionné
de workflows nommés rejouables + revue PR du graphe) — déjà comblé en Markdown par
**blackemperor (18)** (catalogue 5 modes) et **thor (74)** (pipeline 8 phases).

- **Build exécuteur Go (Option A, XL)** → rejeté : compensateur déjà obsolète.
- **Reuse natif (Option B)** → défaut actuel, suffisant, 0 ligne.
- **Format documentaire mince interprété par bruce (Option C, ~L)** → seule option
  build défendable, **sort de l'epic**, en defer conditionnel.

Sort du périmètre de l'epic consolidation-maturité. Réveil selon `reopen_when`.


---

# Annexe — SPEC fusionnée (2026-06-10, règle « un dossier = un CARD.md »)

---
title: SPEC — Workflows déclaratifs pour orchestration déterministe
type: spec-detail
status: ready-for-review
assigned: tony
parent: "[[2026-06-01-SPEC-declarative-workflows]]"
epic: "[[2026-06-01-milestone-consolidation-maturite]]"
agent: tony
mode: audit
created: 2026-06-09
decision: defer
spec: declarative-workflows
tags: [ulk, orchestration, workflows, spec, determinism, bruce, defer]
---

# SPEC — Workflows déclaratifs pour orchestration déterministe

> Cadrage d'ingénierie de CONSOLIDATION-5. Réponse aux 5 critères d'acceptation
> du CARD. **Décision : DEFER** (voir §5). Cette spec prouve que le delta restant
> vs le tool `Workflow` natif est faible et ne justifie pas un build dans l'epic.

## TL;DR

Le CARD du 1er juin raisonnait sur les *Dynamic Workflows* comme primitive
émergente. Depuis (Opus 4.8, Claude Code ≥ 2.1.154), le **tool `Workflow` natif**
est pleinement opérationnel et couvre **~90 % du format YAML proposé** : étapes,
dépendances sans barrière (`pipeline()`), barrière de parallélisme (`parallel()`),
retry implicite, schémas de sortie validés, fallback via `try/catch`, isolation
worktree, budget tokens, reprise par journal. Le vrai delta restant — un
**registre statique versionné de workflows nommés** lisible hors-session — est
mince, partiellement couvert par les CARD faru, et porte le plus fort risque de
sur-ingénierie de tout l'epic (sévérité 🟡 assumée par le CARD lui-même).

---

## 1. Format déclaratif spécifié

Le format proposé par le CARD reste valide *comme cible documentaire*. On le
spécifie ici complètement pour pouvoir le comparer pièce par pièce au natif (§2),
puis trancher (§3-5).

### 1.1 — Schéma

```yaml
workflow: <slug-kebab>           # identifiant unique, requis
description: <une ligne>         # requis
inputs:                          # optionnel — paramètres du run
  - name: target
    default: "."
steps:                           # requis, ≥ 1
  - id: <slug>                   # unique dans le workflow, requis
    agent: <nom-agent-ulk>       # requis (ex: godspeed, sargeras)
    with: { target: "${inputs.target}" }   # optionnel — args passés à l'agent
    depends_on: [<id>, ...]      # optionnel — défaut [] = racine, lancé d'emblée
    parallel_group: <nom>        # optionnel — barrière : tous les membres finissent avant la suite
    retry:                       # optionnel
      max: <int>                 # défaut 0
      backoff: none|linear|exponential   # défaut exponential
    stop_on: error|critical|never         # défaut error
    output_schema: <ref|inline>  # optionnel — validation de la sortie de l'agent
fallback: <nom-agent>            # optionnel — invoqué si interruption/échec terminal
on_complete: <nom-agent>         # optionnel — hook de fin (ex: 2b3 checkpoint)
```

### 1.2 — Exemple 1 : audit dépôt complet (celui du CARD, complété)

```yaml
workflow: audit-repo-complet
description: Scan → audit + sécurité en parallèle → report consolidé
steps:
  - id: scan
    agent: godspeed
    stop_on: error
  - id: audit
    agent: sargeras
    depends_on: [scan]
    retry: { max: 2, backoff: exponential }
    stop_on: critical
  - id: security
    agent: ed209
    depends_on: [scan]            # parallèle à `audit` (même prédécesseur)
    retry: { max: 1 }
  - id: report
    agent: shuri
    depends_on: [audit, security] # barrière implicite : attend les deux
fallback: 2b3                     # checkpoint si interruption
on_complete: 2b3
```

### 1.3 — Exemple 2 : barrière explicite + parallel_group

```yaml
workflow: pre-release-gate
description: Audits parallèles barrés, puis verdict
steps:
  - id: code
    agent: vision
    parallel_group: audits
  - id: perf
    agent: perf-auditor
    parallel_group: audits
  - id: a11y
    agent: a11y-auditor
    parallel_group: audits
  - id: verdict
    agent: blackemperor          # mode release
    depends_on: [audits]         # attend la barrière complète
    stop_on: critical
fallback: robocop
```

### 1.4 — Sémantique d'exécution

| Élément | Sémantique |
|---------|-----------|
| `depends_on: []` (ou absent) | nœud racine — lancé immédiatement |
| deux nœuds, même `depends_on` | exécution **concurrente** (pas de barrière entre eux) |
| `depends_on: [a, b]` | barrière : attend `a` ET `b` (succès ou stop_on respecté) |
| `parallel_group` | sucre syntaxique : tous les membres = barrière nommée |
| `stop_on: error` | échec dur → arrête le workflow, déclenche `fallback` |
| `stop_on: critical` | continue sur warning, arrête sur finding CRITICAL (verify/ed209) |
| `retry.max: n` | re-tente le nœud n fois avant de respecter `stop_on` |
| `fallback` | agent invoqué une fois sur arrêt terminal ou interruption |

C'est un **DAG** (graphe orienté acyclique). Détection de cycle obligatoire au
parse. Pas de boucles, pas de conditions dynamiques (`if`) — délibérément : ces
besoins relèvent du prompt, pas d'un format statique (voir Anti-patterns §6).

---

## 2. Comparaison vs primitives existantes

### 2.1 — Tableau de couverture : format YAML proposé vs tool `Workflow` natif

> Point de cohérence critique signalé par Bruce : le tool natif a beaucoup
> avancé depuis le 1er juin. Comparaison honnête, pièce par pièce.

| Capacité du format | Tool `Workflow` natif (Opus 4.8) | Verdict |
|---|---|---|
| Étapes nommées | `pipeline()` / `parallel()` — steps avec id | ✅ couvert |
| Dépendances sans barrière | `pipeline()` chaîne sans attendre les autres branches | ✅ couvert |
| Parallélisme + barrière | `parallel()` — barrière native | ✅ couvert |
| Retry + backoff | retry implicite par le harness | ✅ couvert (backoff non paramétrable finement) |
| `stop_on` / arrêt conditionnel | `try/catch` + propagation d'erreur | ✅ couvert (sémantique, pas déclarative) |
| Fallback | `try/catch` → branche de secours | ✅ couvert |
| Schéma de sortie validé | schemas de sortie validés natifs | ✅ couvert |
| Isolation par étape | isolation worktree native | ✅ couvert (+ que le format ne spécifie) |
| Budget tokens / run | budget tokens natif | ✅ couvert (le format ne le prévoit même pas) |
| Reprise sur interruption | reprise par journal | ✅ couvert |
| Vérification adversariale | convergence multi-agents native | ✅ **dépasse** le format |
| **Définition versionnée hors-session** | ❌ le workflow est **écrit par Claude à la volée**, pas un fichier réutilisable nommé | 🟡 **delta réel** |
| **Catalogue de workflows nommés rejouables** | ❌ pas de `ulk workflow run audit-repo-complet` | 🟡 **delta réel** |
| **Lisibilité humaine / revue PR du graphe** | ❌ le script généré n'est pas un artefact de repo | 🟡 **delta partiel** |

**Conclusion §2.1** : sur 13 capacités, **10 sont pleinement couvertes** par le
natif, 1 est dépassée (adversarial). Le **delta réel** se réduit à **2,5
capacités** : un *registre statique versionné* de workflows nommés + une
*invocation rejouable* + la *revue PR du graphe*. C'est faible.

### 2.2 — vs Dynamic Workflows (protocole ulk existant)

Les Dynamic Workflows (`_shared/dynamic-workflows-protocol.md`) sont l'usage ulk
du tool natif pour les chantiers **massifs** (16 // , 1000 max, dépôt entier,
migration). Le format proposé vise l'inverse : des workflows **petits, fixes,
nommés et reproductibles** (3-5 étapes). Ce ne sont pas des concurrents — le
format serait une *couche de nommage statique* au-dessus de la même primitive.
Mais ⚠️ le protocole avertit du **coût tokens très élevé** : sortir l'artillerie
parallèle pour un audit de 3 étapes est anti-économique. Pour 3-5 agents
séquencés, un subagent simple ou Agent Teams reste moins cher.

### 2.3 — vs blackemperor (18)

**Recouvrement fort.** blackemperor encode déjà 5 workflows nommés multi-phases
(audit / legacy / release / review / ship) avec parallélisme déclaré
(`Phase 2 (PARALLEL)`), dépendances de phase, gestion d'erreurs par situation
(table « Gestion d'Erreurs et Recovery »), fallback (robocop), et consolidation.
**C'est déjà le « catalogue de workflows nommés » que le format prétend
apporter** — exprimé en Markdown plutôt qu'en YAML. Le format ne le *remplace*
pas ; au mieux il *formaliserait* ce que blackemperor fait en prose. Gain
marginal, coût de migration réel (réécrire 5 modes éprouvés).

### 2.4 — vs thor (74)

thor est un **pipeline fixe de 8 phases** (intake → plan → adversarial → execute
→ self-heal → verify → checkpoint → report) avec retry borné (self-heal max 3),
fallback (flag `needs-human-review`), garde-fous (`refuses:`). C'est, là encore,
un **workflow déclaratif déjà implémenté en Markdown**, avec une boucle de
self-healing que le format YAML statique ne sait pas exprimer (pas de boucles
par design). thor *nourrirait* éventuellement le format (sa pipeline pourrait être
décrite), mais le format ne lui apporte rien — thor a besoin de logique
conditionnelle que le natif/prompt gère mieux.

### 2.5 — Synthèse comparative

> Le besoin du CARD — « graphe d'exécution typé, retry policy, parallélisme
> garanti, stop déclaré » — est **déjà satisfait trois fois** : par le tool
> `Workflow` natif (runtime), par blackemperor (catalogue Markdown), par thor
> (pipeline Markdown). Le seul trou non couvert est *cosmétique/ergonomique* :
> un registre YAML versionné invocable par `ulk workflow run <nom>`.

---

## 3. Recommandation : build vs reuse

### 3.1 — Les trois options du CARD, évaluées

| Option | Description | Tradeoffs | Verdict |
|---|---|---|---|
| **A — Build exécuteur Go léger** | parser YAML + DAG + invocation agents côté CLI | Réimplémente retry/parallélisme/reprise que le natif fait déjà. ~3-4 sem. Dette permanente (compensateur). Doit *appeler* Claude depuis Go → friction. | ❌ rejeté |
| **B — Reuse total natif** | s'appuyer uniquement sur `Workflow` natif + `ultracode` | 0 ligne. Mais workflows non nommés/non versionnés/non rejouables tels quels. | 🟢 défaut actuel — suffisant |
| **C — Format documentaire mince** | YAML interprété par bruce, qui *traduit* en appels natifs au runtime | Pas d'exécuteur custom. bruce lit le YAML, génère le workflow natif. ~1 sem. Donne le nommage + la revue PR sans réécrire le moteur. | 🟡 seule option « build » défendable, mais hors-epic |

### 3.2 — Recommandation

**Reuse (Option B) maintenant. Option C en defer conditionnel.**

Justification (alignée sur la thèse de l'epic « le luxe c'est la soustraction ») :

1. **Le delta réel est de 2,5 capacités cosmétiques** (§2.1), pas un manque
   fonctionnel. Le besoin originel (déterminisme, retry, parallélisme, stop) est
   couvert par le natif.
2. **Build (A) est un compensateur** : il contournerait une limite qui *n'existe
   plus* depuis que le natif a mûri. Frontmatter `durability:` l'exigerait
   `compensatory` avec un `sunset_when` déjà atteint → mort-né.
3. **blackemperor + thor sont déjà le catalogue.** Ajouter un 3ᵉ système de
   workflows nommés viole la règle d'or de l'epic (« un nouvel agent/système
   n'entre que si l'usage prouve un manque »). Aucun usage mesuré ne le prouve.
4. **Option C** ne se justifie que si un besoin réel émerge : ≥ 3 utilisateurs
   demandent à *rejouer un workflow nommé identique* et que blackemperor ne
   couvre pas. À ce moment, C est léger (bruce traduit YAML → natif, pas de
   moteur Go).

---

## 4. Périmètre d'implémentation chiffré

Si Option C était un jour retenue (defer levé) :

| Lot | Description | Effort | Dans l'epic ? |
|---|---|---|---|
| C1 | Schéma YAML + JSON Schema `framework/schemas/workflow.schema.json` + validation (parse, détection cycle) | S (1-2j) | hors-epic |
| C2 | Convention `docs/workflows/<slug>.yml` + 2-3 workflows de référence (audit-repo, pre-release) | XS | hors-epic |
| C3 | Section bruce : lire `docs/workflows/`, traduire en appel `Workflow` natif | M (2-4j) | hors-epic |
| C4 | Golden test structurel + doc `_shared/declarative-workflows-protocol.md` | S | hors-epic |
| **Total C** | | **~L (5-8j)** | **sort de l'epic** |

Option A (exécuteur Go), pour mémoire et rejet : **XL (3-4 sem)** — DAG runner,
gestion d'état, pont Go↔Claude, reprise, tests. Disproportionné pour 🟡 suggestion.

Le CARD prévoit explicitement que ce périmètre « peut sortir de l'epic si trop
lourd ». **Il sort.** L'epic consolidation-maturité doit privilégier #1
(usage-stats), #2 (id-automation), #6 (dogfooding) — tous critiques et alignés
sur la soustraction.

---

## 5. Décision : DEFER

**DEFER** (ni go, ni no-go définitif).

| | |
|---|---|
| **Décision** | DEFER — sortir CONSOLIDATION-5 de l'epic, garder la spec comme référence |
| **Pourquoi pas GO** | delta réel = 2,5 capacités cosmétiques ; build = compensateur déjà obsolète ; viole la règle d'or de l'epic |
| **Pourquoi pas NO-GO** | le besoin *ergonomique* (workflows nommés versionnés rejouables) peut émerger ; on garde Option C documentée et chiffrée |
| **Condition de réveil (`reopen_when`)** | ≥ 3 demandes mesurées (via #1 agent-usage-stats) de *rejouer un workflow nommé identique* que blackemperor (18) ne couvre pas — OU le natif régresse/se ferme |
| **Action immédiate** | bruce passe le CARD en `status: defer`, met à jour l'index de l'epic (5/9 → marqué defer, pas « done ») |

> Cohérence avec le CARD : il anticipe « sinon, defer » et qualifie ce chantier
> de « plus fort risque de sur-ingénierie ». Cette spec confirme le pressentiment
> par la mesure du delta. La souplesse Markdown d'ulk est un **choix**, pas un
> défaut — et le tool natif a comblé l'écart runtime entre-temps.

---

## 6. Anti-patterns écartés (note d'ingénierie)

| Tentation | Pourquoi on l'écarte |
|---|---|
| Conditions `if` / boucles dans le YAML | Recrée un langage de programmation → le prompt et le natif le font mieux. Garder le format = DAG statique pur. |
| Exécuteur Go qui appelle Claude | Inversion de contrôle absurde : le CLI piloterait l'agent. Le natif vit *dans* la session. |
| Remplacer blackemperor/thor par du YAML | Régression : on perd la logique conditionnelle (self-heal de thor) et 5 modes éprouvés. |
| « Devenir LangGraph » | Le CARD l'interdit explicitement. L'objectif était de fermer l'écart *juste assez* — le natif l'a fermé seul. |

---

## 7. Critères d'acceptation du CARD — couverture

- [x] **Format déclaratif spécifié avec exemples** (étapes, dépendances, retry, stop, fallback) → §1
- [x] **Comparaison documentée** vs tool Workflow natif / Dynamic Workflows / blackemperor / thor → §2
- [x] **Recommandation build vs reuse argumentée** (tradeoffs) → §3 (Reuse / defer C)
- [x] **Périmètre d'implémentation chiffré** (peut sortir de l'epic) → §4 (sort : ~L)
- [x] **Décision go / no-go / defer** → §5 (**DEFER** + `reopen_when`)

> Note : le CARD demande de noter la décision *dans le CARD* — laissé à Bruce
> après revue (ne pas modifier le status du CARD ici, par consigne).
