# Évaluation du choix de modèle dans les agents Ulk

> Date : 2026-02-06
> Scope : 47 agents (agents/, agents-vps/, 10-analyze/, 11-deploy/, 12-test/)

---

## Vue d'ensemble

**Avant** (47 agents) :

| Modèle | Agents | % |
|--------|--------|---|
| **opus** | 21 | 45% |
| **sonnet** | 26 | 55% |

**Après** (changements appliqués) :

| Modèle | Agents | % |
|--------|--------|---|
| **opus** | 14 | 30% |
| **sonnet** | 33 | 70% |

Agents modifiés : 4 agents principaux + 7 agents VPS = **11 agents opus → sonnet**.

---

## Matrice complète

### Agents principaux (agents/)

| # | Agent | Modèle actuel | Verdict | Commentaire |
|---|-------|---------------|---------|-------------|
| 00 | godspeed | sonnet | **OK** | Diagnostic rapide, scan de fichiers, rapport structuré. Sonnet est idéal : vitesse + faible coût. |
| 01 | spec-writer | opus | **OK** | Rédaction de spec complète, questions adaptatives par stack, synthèse architecturale. Exige du raisonnement profond. |
| 02 | todo-generator | sonnet | **OK** | Transformation structurée spec → todo. Template-driven, pas de raisonnement complexe. |
| 03 | sync-local | sonnet | **OK** | Synchronisation mécanique de fichiers. Sonnet suffit largement. |
| 04 | task-runner | sonnet | **DISCUTABLE** | Exécute du code, fait des choix d'implémentation, debug des erreurs. La qualité du code produit dépend fortement du modèle. Pour des tâches XS/S sonnet suffit, mais pour M/L/XL le résultat sera meilleur avec opus. |
| 05 | code-auditor | opus | **OK** | Audit multi-dimensionnel (archi, sécu, perf, dette). Requiert un jugement expert et une vision systémique. |
| 06 | a11y-auditor | sonnet | **OK** | Audit basé sur des checklists WCAG normées. Critères objectifs, pas de jugement subjectif. |
| 07 | perf-auditor | sonnet | **OK** | Audit de performance avec métriques mesurables. Workflow structuré, critères objectifs. |
| 09 | context-generator | sonnet | **OK** | Synthèse 15K chars. Travail de compression, pas de raisonnement profond. |
| 11 | robocop | opus | **OK** | Diagnostic et correction de bugs variés. Requiert du raisonnement causal, compréhension de contexte, et capacité à écrire des correctifs fiables. |
| 13 | documentalist | sonnet | **OK** | Organisation et nettoyage de docs. Tâche structurée. |
| 15-frontend/01 | brique | opus | **OK** | Transformation Figma/HTML → composants shadcn/ui. Requiert compréhension de design systems et mapping intelligent. |
| 15-frontend/02 | frontend-qa | sonnet | **DISCUTABLE** | 3 modes d'audit dont "shadcn deep audit" qui demande une expertise pointue. Le mode full audit requiert aussi une vision systémique. Opus améliorerait la qualité des recommandations. |
| 17 | code-simplifier | opus | **OK** | Identification d'opportunités de simplification. Requiert jugement architectural. |
| 18 | blackemperor | opus | **OK** | Orchestrateur 5 modes. Décisions de routage et coordination complexes. |
| 21 | notion-importer | sonnet | **OK** | Import unidirectionnel, transformation structurée. |
| 24 | brigitte | sonnet | **OK** | Communication non-tech + sync. Sonnet gère bien la rédaction simple. |
| 25 | bruce | opus | **OK** | Orchestrateur principal, diagnostic d'état, routing entre agents. Cerveau du système. |
| 26 | picsou | ~~opus~~ **sonnet** | **CHANGÉ** | Estimation de coûts basée sur des grilles de prix connues. Comparaison structurée entre providers. Lookup + calcul, pas de raisonnement profond. |
| 27 | steve | opus | **OK** | Design d'API multi-plateforme Apple + génération SwiftUI. Requiert expertise architecturale. |
| 31 | ranma | opus | **OK** | Planification de migration technologique. Requiert une compréhension profonde de deux écosystèmes et des stratégies de migration. |
| 32 | seo-auditor | sonnet | **OK** | Audit basé sur des critères normés (meta, schema.org, Core Web Vitals). Checklists objectives. |
| 34 | gandalf | sonnet | **OK** | Monitoring de contexte, rappels de bonnes pratiques. Tâche simple et bien définie. |
| 15-frontend/03 | visual-auditor | opus | **OK** | Audit visuel via Chrome DevTools MCP. Requiert interprétation de screenshots et analyse DOM/CSS croisée. |
| 36 | marketing-maestro | opus | **DISCUTABLE** | CRO + copywriting + analytics. Le copywriting et l'analyse conversion bénéficient d'opus, mais le setup analytics et l'audit technique pourraient être sonnet. Opus reste justifiable pour la qualité du copywriting. |
| 37 | beetlejuice | sonnet | **OK** | Transformation MD → Notion. Mapping structuré. |
| 38 | sensei | opus | **DISCUTABLE** | Explication pédagogique. La qualité pédagogique d'opus est supérieure (meilleurs analogies, meilleures visualisations), mais pour des explications basiques sonnet suffit. Opus se justifie si on veut une pédagogie de haut niveau. |
| 15-frontend/04 | backoffice-auditor | opus | **OK** | Audit de cohérence UX/UI nécessitant une vision systémique sur l'ensemble du back-office. |
| 15-frontend/05 | svg-analyzer | ~~opus~~ **sonnet** | **CHANGÉ** | Inventaire de pages/composants + appels API Shad2SVG. Scan structuré + construction de payloads API. |
| 15-frontend/06 | pencil-generator | ~~opus~~ **sonnet** | **CHANGÉ** | Scan Next.js + génération de fichiers .pen. Cartographie et mapping structuré. |
| 40 | astride | ~~opus~~ **sonnet** | **CHANGÉ** | Code review sarcastique en français. Les conseils techniques sont structurés, sonnet avec un bon prompt produit des résultats comparables. |

### Stack Analyzers (10-analyze/)

| Agent | Modèle actuel | Verdict | Commentaire |
|-------|---------------|---------|-------------|
| analyze-astro | sonnet | **OK** | Inventaire structuré + détection de patterns. |
| analyze-next | sonnet | **OK** | Idem. |
| analyze-nuxt | sonnet | **OK** | Idem. |
| analyze-spip | sonnet | **OK** | Idem. |
| analyze-swiftui | sonnet | **OK** | Idem. |

### Deploy Agents (11-deploy/)

| Agent | Modèle actuel | Verdict | Commentaire |
|-------|---------------|---------|-------------|
| deploy-vercel | sonnet | **OK** | Workflow d'automatisation. |
| deploy-netlify | sonnet | **OK** | Idem. |
| deploy-cloudflare | sonnet | **OK** | Idem. |
| deploy-docker | sonnet | **OK** | Idem. |
| deploy-aws | sonnet | **OK** | Idem. |

### Test Agents (12-test/)

| Agent | Modèle actuel | Verdict | Commentaire |
|-------|---------------|---------|-------------|
| test-unit | sonnet | **OK** | Génération de tests structurés. |
| test-e2e | sonnet | **OK** | Idem. |

### VPS Agents (agents-vps/) — 17 agents

**Conservés en opus (10 agents critiques) :**

| Agent | Modèle | Raison |
|-------|--------|--------|
| orchestrateur-vps | opus | Coordination de 15 agents, décisions de routage |
| audit-vps | opus | Analyse de vulnérabilités, jugement de risques |
| securite-vps | opus | Hardening sécurité — les erreurs coûtent cher |
| reseau-vps | opus | DNS, reverse proxy, TLS — config critique |
| docker-vps | opus | Infrastructure conteneurisée, conséquences critiques |
| deploiement-vps | opus | Déploiements, rollbacks, migrations DB |
| cicd-vps | opus | Pipelines CI/CD, impact sur toute la chaîne |
| incidents-vps | opus | Diagnostic de pannes en prod |
| migration-vps | opus | Transferts d'infrastructure, zéro perte |
| compliance-vps | opus | RGPD, audit d'accès, traçabilité |

**Changés vers sonnet (7 agents mécaniques) :**

| Agent | Modèle | Raison du changement |
|-------|--------|----------------------|
| monitoring-vps | ~~opus~~ **sonnet** | Installation d'outils + config dashboards = workflow structuré |
| backups-vps | ~~opus~~ **sonnet** | Scripts de backup + rotation = automatisation template |
| couts-ressources-vps | ~~opus~~ **sonnet** | Surveillance CPU/RAM/disk = lecture de métriques |
| documentation-vps | ~~opus~~ **sonnet** | Rédaction de runbooks = travail structuré |
| cleanup-vps | ~~opus~~ **sonnet** | Nettoyage images/logs/volumes = commandes mécaniques |
| environnements-vps | ~~opus~~ **sonnet** | Gestion .env et isolation = config structurée |
| installateur-vps | ~~opus~~ **sonnet** | Installation de services = procédures connues |

---

## Changements appliqués

### 11 agents opus → sonnet

**Agents principaux (4) :**
- `26-picsou.md` — lookup structuré, pas de raisonnement profond
- `15-frontend/05-svg-analyzer.md` — scan + appels API = workflow mécanique
- `15-frontend/06-pencil-generator.md` — cartographie + mapping structuré
- `40-astride.md` — conseils techniques structurés, sonnet suffit

**Agents VPS (7) :**
- `07-monitoring.md` — installation d'outils + dashboards
- `08-backups.md` — scripts de backup + rotation
- `09-couts-ressources.md` — lecture de métriques
- `12-documentation.md` — rédaction structurée
- `14-cleanup.md` — commandes de nettoyage
- `15-environnements.md` — gestion .env + isolation
- `16-installateur.md` — procédures d'installation connues

**Fichiers commands/ synchronisés :** 7 fichiers dans `commands/vps/` mis à jour.

### Agents discutables non modifiés

| Agent | Modèle | Raison de ne pas changer |
|-------|--------|--------------------------|
| **04-task-runner** | sonnet | Volume élevé d'utilisation justifie sonnet |
| **15-frontend/02-frontend-qa** | sonnet | 2/3 modes OK en sonnet |
| **36-marketing-maestro** | opus | Copywriting CRO bénéficie d'opus |
| **38-sensei** | opus | Pédagogie de haut niveau bénéficie d'opus |

---

## Critères de décision utilisés

Un agent justifie **opus** quand il requiert :
1. **Raisonnement causal** — diagnostic de bugs, analyse de vulnérabilités
2. **Vision systémique** — architecture, audit multi-dimensionnel
3. **Jugement expert** — choix architecturaux, stratégie de migration
4. **Coordination complexe** — orchestration de plusieurs agents/phases
5. **Conséquences critiques** — sécurité, infrastructure, code de production

Un agent peut rester en **sonnet** quand :
1. Le workflow est **template-driven** — checklists, critères normés
2. Le travail est **structuré** — scan, inventaire, mapping
3. Les erreurs sont **rattrapables** — docs, rapports, estimations
4. La **vitesse** est prioritaire — diagnostics, syncs
5. Le **volume d'utilisation** est élevé — économie d'échelle

---

## Impact estimé

En passant 11 agents de opus à sonnet :
- **Réduction de coût** : ~40-60% sur ces 11 agents
- **Gain de vitesse** : réponses ~2-3x plus rapides pour ces agents
- **Perte de qualité** : marginale pour ces cas d'usage (workflows structurés/mécaniques)
- **Distribution finale** : 14 opus (30%) / 33 sonnet (70%)

Les agents discutables (task-runner, frontend-qa, marketing-maestro, sensei) sont laissés en l'état.
