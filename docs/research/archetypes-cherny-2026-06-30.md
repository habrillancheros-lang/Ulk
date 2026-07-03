---
title: "Les 5 archétypes de Boris Cherny → roster ulk"
date: 2026-06-30
tags: [archetypes, roster, spheres, product, organisation, cherny]
status: active
source: "https://x.com/bcherny — thread 2026-06-29 (16K likes, 2.1M vues)"
---

# 🎭 Les 5 archétypes de Boris Cherny → roster ulk

> **Objet** : confronter la taxonomie de rôles proposée par Boris Cherny (créateur de Claude Code) à l'architecture d'agents d'ulk, et en tirer un mapping actionnable archétype → sphère → agents.
> **Déclencheur** : discussion sur le thread `@bcherny`, observation que l'équipe Claude Code se lit en **5 archétypes** découplés de la fonction (eng / product / design / DS).

---

## 1. La thèse de Cherny

Quand engineering, product, design et data science fusionnent en un « nouveau type de rôle », ce qui reste discriminant n'est plus la **fonction métier** mais le **tempérament** projeté sur le cycle de vie produit. Cherny identifie 5 archétypes :

| # | Archétype | Définition (Cherny) |
|---|-----------|---------------------|
| 1 | **Prototyper** | Génère des idées neuves ; en sort beaucoup, dont la plupart ne *shippent* pas. |
| 2 | **Builder** | Transforme vite un prototype/idée en produit ou infra production-grade. |
| 3 | **Sweeper** | Nettoie l'UI, simplifie le code et le système, *unship*, optimise la perf. |
| 4 | **Grower** | Itère sur un produit déjà construit pour améliorer le Product-Market Fit. |
| 5 | **Maintainer** | Possède un système mature : sécurité, fiabilité, vitesse, efficacité à l'échelle. |

Deux corollaires plus importants que la liste elle-même :

1. **Le rôle se découple de la fonction.** Un designer peut être un Prototyper, un PM un Sweeper. L'IA absorbe l'exécution domaine-spécifique ; ce qui reste rare, c'est le tempérament.
2. **Le bon mix dépend du stade PMF** :
   - **pre-PMF** → `1 + 2 + 3`
   - **growing (PMF trouvé)** → `2 + 3 + 4` + un peu de `5`
   - **strong PMF** → `3 + 4 + 5` + un peu de `2`

---

## 2. Pourquoi c'est pertinent pour ulk

ulk *instancie déjà* cette idée — mais avec des **agents** au lieu d'humains. Les 9 sphères découpent le roster par fonction (orchestration, build, audit, docs…) ; les 5 archétypes le découpent **orthogonalement**, par moment du cycle de vie. Le croisement des deux donne une grille de lecture produit du roster.

L'archétype le plus sous-valorisé partout — le **Sweeper** (celui qui *unship*, simplifie, optimise) — est précisément celui qu'ulk a déjà industrialisé : `/simplify`, anti-patterns de concision, verify (65), robocop (11). Validation externe de l'orientation du framework.

---

## 3. Mapping archétype → agents ulk

Un agent peut chevaucher 2 archétypes (Cherny note que la plupart des gens couvrent 2-3 rôles). L'archétype **primaire** est en gras.

### 1 — Prototyper *(idéation, exploration, 0→1)*
| Agent | # | Rôle |
|-------|---|------|
| **loki** | 75 | Explore le codebase overnight, génère des cards de backlog |
| **stark** | 58 | Génère un design system complet depuis un brief de marque |
| **tony** | 50 | Recommande stack & archi pour projet neuf ou legacy |
| **agamotto** | 17 | Extrait un design system depuis Figma/Penpot |
| **happy** | 49 | Conçoit une API REST/GraphQL (OpenAPI 3.1) avant build |

### 2 — Builder *(prototype/idée → production-grade)*
| Agent | # | Rôle |
|-------|---|------|
| **task-runner** | 04 | Implémente les tâches du backlog une à une |
| **brique** | 01-front | Figma/Tailwind → composants shadcn |
| **isaac** | 27 | Starter kit Swift 6 / SwiftUI compilable |
| **andreide** | 48 | Starter kit Kotlin/Compose ou Flutter |
| **thor** | 74 | Exécute n'importe quelle tâche autonome overnight |
| deploy-* | — | Mise en production (Vercel, Fly, Docker, Cloudflare…) |

### 3 — Sweeper *(nettoyage, simplification, unship, perf)*
| Agent | # | Rôle |
|-------|---|------|
| **robocop** | 11 | Fixe tous types d'erreurs (runtime/compil/test) |
| **verify** | 65 | Conformité spec ↔ code (completeness × correctness × coherence) |
| **2b3** | 08 | Checkpoint : typecheck, lint, test, simplify, commit |
| **hardcode** | 72 | Traque et corrige les données en dur (secrets, env) |
| **doc-reset** | 68 | Répare la doc projet dérivée |
| khadgar / visual-auditor | 02 / 03 | Audit front : nettoyage UX/UI |

### 4 — Grower *(itération produit, PMF)*
| Agent | # | Rôle |
|-------|---|------|
| **obiwan** | 61 | Chief Product Officer — audit produit, roadmap, PMF |
| **bruce** | 25 | Orchestrateur principal — pilote le cycle produit |
| **frodo** | 62 | Audit UX/UI multi-générationnel |
| **minitel** | 67 | Microcopy + audit des flux UX |
| **brigitte** | 24 | Communique les changements produit (interne/externe) |
| **benjamin** | 64 | Avocat du diable + due diligence sur les hypothèses |

### 5 — Maintainer *(système mature : sécurité, fiabilité, scale)*
| Agent | # | Rôle |
|-------|---|------|
| **sargeras** | 45 | Audit omniscient 10 axes |
| **ed209** | 52 | Audit sécurité applicative OWASP |
| **ci-guard** | 54 | Auto-fix des échecs CI |
| **picsou** | 56 | Coûts d'hébergement, optimisation ressources |
| **gandalf** | 34 | Hygiène de contexte / session |
| sphère Intendants | — | 17 agents VPS (monitoring, backups, sécurité, incidents…) |

---

## 4. Mapping archétype → sphère

Les 5 archétypes ne remplacent pas les 9 sphères : ils les **traversent**. Voici le centre de gravité de chaque sphère sur l'axe du cycle de vie.

| Sphère (Arcana) | Rôle | Archétype dominant |
|-----------------|------|--------------------|
| I — Souverains | Orchestration | **4 Grower** (bruce) + 1 Prototyper (loki) |
| II — Oracles | Stratégie & conseil | **1 Prototyper** (tony) + 4 Grower (obiwan, frodo) |
| III — Forgerons | Build & création | **2 Builder** (brique, isaac, andreide) |
| IV — Juges | Audit & sécurité | **5 Maintainer** (sargeras, ed209) + 3 Sweeper |
| V — Scribes | Documentation | **3 Sweeper** (doc-reset) + 1 Prototyper (agamotto) |
| VI — Gardiens | Contexte & hygiène | **3 Sweeper** (verify, robocop, 2b3) |
| VII — Messagers | Sync & déploiement | **2 Builder** (deploy-*) + 5 Maintainer (routine, ci-guard) |
| VIII — Intendants | Infra VPS | **5 Maintainer** (intégralement) |
| IX — Économes | Coûts & trésor | **5 Maintainer** (picsou) |

**Lecture** : le roster ulk est lourdement pondéré côté **Sweeper + Maintainer** (sphères IV, VI, VIII, IX). C'est cohérent avec un outil de dev mature qui privilégie la rigueur (audit, hygiène, infra) à l'idéation pure. Le **Prototyper** est le tempérament le moins représenté — par design : l'idéation reste la part humaine.

---

## 5. Le mix selon le stade — appliqué à ulk

En transposant la règle PMF de Cherny au choix des agents à mobiliser selon le stade d'un projet :

| Stade projet | Mix Cherny | Agents ulk à mobiliser |
|--------------|-----------|------------------------|
| **pre-PMF** (idée neuve) | 1+2+3 | tony (50) → stark (58)/happy (49) → task-runner (04) → robocop (11) |
| **growing** (PMF trouvé) | 2+3+4 +5 | task-runner (04) → verify (65) → obiwan (61)/frodo (62) → sargeras (45) |
| **strong PMF** (scale) | 3+4+5 +2 | 2b3 (08)/verify (65) → obiwan (61) → ed209 (52)/picsou (56)/Intendants |

C'est exactement la logique de routage de **bruce (25)** : il détecte le stade via godspeed (00) puis mobilise le sous-ensemble pertinent. Le cadre Cherny en donne une justification produit lisible.

---

## 6. Réserves

- **Taxonomie, pas science.** 5 boîtes, c'est cognitivement satisfaisant mais arbitraire (où est le « Connecteur » qui aligne, ou le « Tueur » qui décide d'arrêter ?). Le découpage colle à *Claude Code* parce que c'est un outil dev ; il généralise moins bien à un produit régulé ou très ops.
- **Spectre, pas type MBTI.** Cherny le dit : la plupart des gens couvrent 2-3 rôles. À ne pas figer en étiquette (« je suis un Prototyper » comme excuse pour ne jamais finir).
- **Métrique sociale ≠ vérité.** 16K likes / 2.1M vues : un thread qui *flatte* (chacun s'y reconnaît). À pondérer.

---

## 7. À retenir pour ulk

1. Le cadre Cherny est une **validation externe** du découpage par sphères : l'orthogonalité fonction × cycle-de-vie tient.
2. La pépite actionnable est le **mix-selon-PMF** (§5) — déjà câblé dans la logique de routage de bruce, mais jamais documenté comme tel.
3. Le roster est **Sweeper/Maintainer-lourd** : assumé pour un outil de dev mature ; l'idéation (Prototyper) reste la part humaine.
