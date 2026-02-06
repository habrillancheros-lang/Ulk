# Évaluation du choix de modèle dans les agents Ulk

> Date : 2026-02-06
> Scope : 47 agents (agents/, agents-vps/, 10-analyze/, 11-deploy/, 12-test/)

---

## Vue d'ensemble

| Modèle | Agents | % |
|--------|--------|---|
| **opus** | 21 | 45% |
| **sonnet** | 26 | 55% |

Aucun agent ne manque de déclaration `model:`.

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
| 14 | brique | opus | **OK** | Transformation Figma/HTML → composants shadcn/ui. Requiert compréhension de design systems et mapping intelligent. |
| 16 | frontend-qa | sonnet | **DISCUTABLE** | 3 modes d'audit dont "shadcn deep audit" qui demande une expertise pointue. Le mode full audit requiert aussi une vision systémique. Opus améliorerait la qualité des recommandations. |
| 17 | code-simplifier | opus | **OK** | Identification d'opportunités de simplification. Requiert jugement architectural. |
| 18 | blackemperor | opus | **OK** | Orchestrateur 5 modes. Décisions de routage et coordination complexes. |
| 21 | notion-importer | sonnet | **OK** | Import unidirectionnel, transformation structurée. |
| 24 | brigitte | sonnet | **OK** | Communication non-tech + sync. Sonnet gère bien la rédaction simple. |
| 25 | bruce | opus | **OK** | Orchestrateur principal, diagnostic d'état, routing entre agents. Cerveau du système. |
| 26 | picsou | opus | **SURCOTÉ** | Estimation de coûts basée sur des grilles de prix connues. Comparaison structurée entre providers. Sonnet suffirait — le travail est principalement du lookup + calcul, pas du raisonnement profond. |
| 27 | steve | opus | **OK** | Design d'API multi-plateforme Apple + génération SwiftUI. Requiert expertise architecturale. |
| 28 | svg-analyzer | opus | **SURCOTÉ** | Inventaire de pages/composants + appels API Shad2SVG. Le travail est essentiellement du scan structuré + construction de payloads API. Sonnet suffirait. |
| 31 | ranma | opus | **OK** | Planification de migration technologique. Requiert une compréhension profonde de deux écosystèmes et des stratégies de migration. |
| 32 | seo-auditor | sonnet | **OK** | Audit basé sur des critères normés (meta, schema.org, Core Web Vitals). Checklists objectives. |
| 33 | pencil-generator | opus | **SURCOTÉ** | Scan Next.js + génération de fichiers .pen. Travail de cartographie et de mapping structuré, similaire à svg-analyzer. Sonnet suffirait. |
| 34 | gandalf | sonnet | **OK** | Monitoring de contexte, rappels de bonnes pratiques. Tâche simple et bien définie. |
| 35 | visual-auditor | opus | **OK** | Audit visuel via Chrome DevTools MCP. Requiert interprétation de screenshots et analyse DOM/CSS croisée. |
| 36 | marketing-maestro | opus | **DISCUTABLE** | CRO + copywriting + analytics. Le copywriting et l'analyse conversion bénéficient d'opus, mais le setup analytics et l'audit technique pourraient être sonnet. Opus reste justifiable pour la qualité du copywriting. |
| 37 | beetlejuice | sonnet | **OK** | Transformation MD → Notion. Mapping structuré. |
| 38 | sensei | opus | **DISCUTABLE** | Explication pédagogique. La qualité pédagogique d'opus est supérieure (meilleurs analogies, meilleures visualisations), mais pour des explications basiques sonnet suffit. Opus se justifie si on veut une pédagogie de haut niveau. |
| 39 | backoffice-auditor | opus | **OK** | Audit de cohérence UX/UI nécessitant une vision systémique sur l'ensemble du back-office. |
| 40 | astride | opus | **SURCOTÉ** | Code review sarcastique en français. Le style littéraire bénéficie d'opus, mais les conseils techniques sous-jacents sont structurés. Sonnet avec un bon prompt produirait des résultats comparables. L'argument "qualité littéraire" est faible vs le surcoût. |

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

### VPS Agents (agents-vps/)

| Agent | Modèle actuel | Verdict | Commentaire |
|-------|---------------|---------|-------------|
| orchestrateur-vps | opus | **OK** | Coordination de 15 agents, décisions de routage. |
| audit-vps | opus | **DISCUTABLE** | Inventaire système (OS, users, ports, services). Essentiellement du scan + rapport. Sonnet suffirait pour la partie inventaire, mais l'analyse de vulnérabilités justifie opus. |
| securite-vps | opus | **OK** | Hardening de sécurité. Les erreurs coûtent cher. Opus est justifié. |
| docker-vps | opus | **DISCUTABLE** | Gestion docker-compose. La partie infrastructure est critique, mais beaucoup de tâches sont structurées (créer des fichiers compose, gérer des volumes). Sonnet suffirait pour la majorité des cas. |
| *Autres VPS agents* | opus | **VARIABLE** | Tous les 16 agents VPS sont en opus. Pour les tâches mécaniques (backup, monitoring, DNS), sonnet suffirait. Pour les tâches critiques (sécurité, migration), opus est justifié. |

---

## Synthèse des recommandations

### Agents à downgrader vers sonnet (économie directe)

| Agent | Raison |
|-------|--------|
| **26-picsou** | Comparaison de prix = lookup structuré, pas de raisonnement profond |
| **28-svg-analyzer** | Scan + appels API = workflow mécanique |
| **33-pencil-generator** | Cartographie + génération de fichiers = mapping structuré |
| **40-astride** | Le style littéraire ne justifie pas le surcoût d'opus |

### Agents où opus est discutable mais défendable

| Agent | Raison de garder opus |
|-------|----------------------|
| **04-task-runner** (sonnet) | Pourrait bénéficier d'opus pour les tâches M/L/XL mais le volume d'utilisation justifie sonnet |
| **16-frontend-qa** (sonnet) | Le mode "shadcn deep audit" bénéficierait d'opus mais les 2 autres modes sont OK en sonnet |
| **36-marketing-maestro** (opus) | Le copywriting de qualité justifie opus marginalement |
| **38-sensei** (opus) | La pédagogie de haut niveau justifie opus marginalement |

### Agents VPS à réévaluer

Sur les 16 agents VPS en opus, environ 5-6 pourraient passer en sonnet :
- Agents de backup/restore
- Agents de monitoring/alerting
- Agents de gestion DNS
- Agents de gestion de logs

À conserver en opus :
- Orchestrateur VPS
- Sécurité VPS
- Migration VPS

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

En passant les 4 agents "surcotés" de opus à sonnet :
- **Réduction de coût** : ~40-60% sur ces agents spécifiques
- **Gain de vitesse** : réponses ~2-3x plus rapides
- **Perte de qualité** : marginale pour ces cas d'usage

Les agents discutables sont laissés à l'appréciation du mainteneur selon l'usage réel observé.
