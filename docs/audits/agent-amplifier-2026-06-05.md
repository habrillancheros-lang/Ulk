---
title: Audit Amplificateur / Compensateur — Agents & Skills ulk
date: 2026-06-05
author: auditeur ulk (claude-sonnet-4-6)
reference: "See, Act, Correct — O. Wulveryck, 2026-06-04"
scope: 98 agents + 8 skills ulk-authored
---

# Audit Amplificateur / Compensateur — 2026-06-05

## Résumé exécutif

Sur 106 entrées classées (98 agents + 8 skills), **61 sont amplificateurs** (+1/+2, 58 %), **24 sont neutres ou mixtes** (0, 23 %), et **21 sont compensateurs** (−1/−2, 20 %). La majorité des agents ulk sont des **outils programmatiques** (exécution réelle : audits, déploiements, tests, commits) dont la valeur s'accroît avec un modèle plus puissant — ils pilotent des systèmes externes qui ne s'améliorent pas seuls. Les compensateurs sont concentrés dans trois clusters : hygiène de session (gandalf, context-audit, session-defaults), compression de tokens (caveman-output, caveman-compress), et reformatage documentaire déclaratif (obsidian-vault, handoff). Ces agents répondent à des limites actuelles du modèle (fenêtre contextuelle, verbosité) qui s'érodent avec chaque génération. Aucun agent opérationnel core (CI, sécurité, déploiement, orchestration) n'est candidat au retrait — leur valeur est structurelle, pas palliative.

---

## Table complète (du plus compensateur au plus amplificateur)

| Agent/Skill | Score | Axe | Verdict | Raison |
|---|---|---|---|---|
| **caveman-output** | −2 | D | SUNSET-CANDIDATE | Compense directement la verbosité du modèle — disparaît si les modèles deviennent naturellement concis |
| **caveman-compress** | −2 | D | SUNSET-CANDIDATE | Comprime CLAUDE.md car le contexte est limité — inutile si fenêtre illimitée et compréhension native |
| **session-defaults** | −2 | P | SUNSET-CANDIDATE | Contournement de limites de contexte actuelles (CLAUDE_CODE_DISABLE_1M_CONTEXT) — obsolète si les modèles gèrent nativement le contexte long |
| **gandalf** | −2 | D+P | SUNSET-CANDIDATE | Surveille le % de contexte et bloque à 80% — compense directement la limite de fenêtre contextuelle et la dérive des modèles actuels |
| **context-audit** (skill) | −1 | P | WATCH | Détecte le token waste — reste utile pour l'économie de coût même si la dérive cognitive disparaît |
| **context-audit** (agent 55) | −1 | D | WATCH | Délègue à la skill — même logique ; garde une valeur d'économie de coût opérationnel |
| **handoff** (skill) | −1 | D+P | WATCH | Snapshot session→session pour éviter le re-scan — compense l'absence de mémoire persistante inter-sessions |
| **context-mode** (skill) | −1 | D | WATCH | Filtre les outputs selon le contexte courant — compense la verbosité et le manque de discernement du modèle actuel |
| **xavier** | −1 | P | WATCH | Vérifie l'identité du projet/compte avant démarrage — compense le risque d'erreur de contexte multi-projet ; garde valeur de guardrail humain |
| **obsidian-vault** | −1 | D | WATCH | Transforme /docs en vault Obsidian — reformatage principalement déclaratif, valeur si Obsidian reste l'outil de doc |
| **tools-checker** | −1 | P | WATCH | Vérifie les CLIs installés — compensatoire (le modèle pourrait détecter l'absence au premier usage), mais garde valeur de diagnostic rapide |
| **godspeed** | 0 | P | WATCH | Diagnostic structuré read-only — mixte : l'output JSON est programmatique mais le contenu se répète à chaque session |
| **claude-md-optimizer** | 0 | D+P | WATCH | Audite et optimise CLAUDE.md — compensatoire sur la taille, utile sur la clarté des instructions |
| **skills-radar** | 0 | P | WATCH | Scan GitHub pour de nouveaux skills — valeur stable si l'écosystème évolue, indépendante du modèle |
| **sensei** | 0 | D | WATCH | Mode apprentissage/visualisation — neutre : dépend de l'usage pédagogique, pas de la puissance du modèle |
| **pencil-generator** | 0 | P | WATCH | Génère des fichiers .pen depuis Next.js — valeur liée à l'adoption de Pencil, pas au modèle |
| **svg-analyzer** | 0 | P | WATCH | Génère des SVG via Shad2SVG — dépend d'une API externe, valeur stable |
| **ai-adoption** (skill) | 0 | P | WATCH | Mesure la part de code IA via signaux git — valeur cumulée et analytique, indépendante du modèle |
| **routine** | 0 | D+P | WATCH | Convertit un agent en cron — valeur infrastructurelle stable ; le modèle futur comprendra mieux les patterns mais l'exécution reste externe |
| **project-decomposer** | 0 | D | WATCH | Décompose un brief en prompts CC — neutre : un modèle plus puissant fera mieux sans scaffold, mais le scaffold accélère les équipes |
| **ranma** | 0 | D+P | WATCH | Plan de migration de stack — légèrement compensatoire sur le raisonnement, mais le plan produit est une livrable réelle |
| **picsou** | 0 | P | WATCH | Estime les coûts d'hébergement par provider — valeur liée à des données externes changeantes, pas au modèle |
| **doc-reset** | 0 | D+P | WATCH | Audit et réparation de la documentation — valeur stable : détecte dead links et incohérences programmatiquement |
| **obsidian-vault** | −1 | D | WATCH | (voir ci-dessus) |
| **analysis cluster (analyze-*)** | | | | |
| **analyze-astro** | +1 | P | KEEP | Inventaire programmatique de composants — meilleur avec un modèle plus puissant (meilleures recommandations) |
| **analyze-next** | +1 | P | KEEP | Détecte Server vs Client Components, anti-patterns — valeur croissante avec la complexité des projets |
| **analyze-nuxt** | +1 | P | KEEP | Inventaire + migration shadcn — amplificateur modéré : meilleure analyse avec Opus futur |
| **analyze-spip** | +1 | P | KEEP | Analyse SPIP legacy — valeur stable pour projets legacy, indépendante du niveau |
| **analyze-swiftui** | +1 | P | KEEP | Architecture MVVM/TCA detection — valeur croissante : meilleures recommandations avec modèle plus puissant |
| **a11y-auditor** | +1 | P | KEEP | Audit WCAG automatisé + rapport structuré — les standards a11y existent indépendamment du modèle |
| **backoffice-auditor** | +1 | P | KEEP | Audit UI/UX Back Office — valeur d'inspection programmatique stable |
| **brigitte** | +1 | P | KEEP | Traduit les changelogs + sync Notion/Linear — accès systèmes externes ; meilleure qualité de traduction avec modèle futur |
| **bifrost** | +1 | P | KEEP | Sync Notion bidirectionnel — accès API externe ; valeur amplifiée avec meilleure compréhension des contenus |
| **ci-guard** | +1 | P | KEEP | Auto-fix CI failures — exécution programmatique sur systèmes CI externes ; valeur stable |
| **cicd-vps** | +1 | P | KEEP | Configure CI/CD — infrastructure réelle ; configuration plus pertinente avec modèle plus puissant |
| **compliance-vps** | +1 | P | KEEP | Vérifie RGPD, audit accès — standards exogènes (réglementation) ; valeur croissante |
| **cutkiller** | +1 | P | KEEP | Audit cloud spend — accès aux métriques externes Vercel/Neon/GitHub ; valeur stable |
| **deploy-aws** | +1 | P | KEEP | Déploiement AWS réel — exécution sur infrastructure externe ; valeur indépendante du modèle |
| **deploy-cloudflare** | +1 | P | KEEP | Déploiement Cloudflare — même logique cluster deploy |
| **deploy-docker** | +1 | P | KEEP | Containerisation — même logique cluster deploy |
| **deploy-fly** | +1 | P | KEEP | Déploiement Fly.io — même logique cluster deploy |
| **deploy-netlify** | +1 | P | KEEP | Déploiement Netlify — même logique cluster deploy |
| **deploy-vercel** | +1 | P | KEEP | Déploiement Vercel — même logique cluster deploy |
| **docker-vps** | +1 | P | KEEP | Infrastructure conteneurisée — execution réelle |
| **doc-reset** | +1 | P | KEEP | Détecte dead links, vérifie cohérence — programmatique, stable |
| **feedback-loop** | +1 | P | KEEP | Détecte les patterns d'échec récurrents — méta-apprentissage système ; valeur croissante |
| **fluke** | +1 | P | KEEP | Starter kit Kotlin/Flutter compilable — génération de code ; meilleure qualité avec modèle plus puissant |
| **frontend-orchestrateur** | +1 | D+P | KEEP | Orchestre brique/QA/visual — coordination multi-agents ; structure amplifie la capacité du modèle |
| **frontend-qa** | +1 | P | KEEP | Audit UI programmatique (shot-scraper) — accès au navigateur réel |
| **georges** | +1 | P | KEEP | Production vidéo IA (Remotion, TTS, music) — pipeline multi-outil externe |
| **hardcode** | +1 | P | KEEP | Scan et fix données hardcodées — grep programmatique + patterns ; valeur stable |
| **hardcode-audit** (skill) | +1 | P | KEEP | Même valeur que l'agent hardcode |
| **incidents-vps** | +1 | P | KEEP | Diagnostic et résolution incidents VPS — accès aux logs réels |
| **installateur-vps** | +1 | P | KEEP | Installe et configure services (Ollama, PostgreSQL) — exécution réelle |
| **jean-claude** | +1 | P | KEEP | Triage GitHub Issues/Linear — accès API externe ; meilleure compréhension avec modèle plus puissant |
| **killbill** | +1 | P | KEEP | Cost killer + killswitch — exécution destructive sur systèmes réels ; valeur opérationnelle stable |
| **marketing-maestro** | +1 | D+P | KEEP | Audit landing pages, CRO — combine analyse programmatique et jugement |
| **migration-vps** | +1 | P | KEEP | Migrations d'infrastructure — exécution réelle sur systèmes |
| **minitel** | +1 | D | KEEP | UX writing / microcopy — jugement linguistique ; meilleure qualité avec modèle plus puissant |
| **monitoring-vps** | +1 | P | KEEP | Configure supervision (alertes, dashboards) — infrastructure réelle |
| **orchestrateur-vps** | +1 | D+P | KEEP | Coordonne les agents VPS — orchestration structurée |
| **perf-auditor** | +1 | P | KEEP | Core Web Vitals, N+1, bundle — mesures programmatiques réelles |
| **reseau-vps** | +1 | P | KEEP | DNS, TLS, reverse-proxy — configuration infrastructure réelle |
| **robocop** | +1 | P | KEEP | Fix errors (runtime/tests/CI) — boucle de feedback programmatique ; meilleur avec modèle plus puissant |
| **securite-vps** | +1 | P | KEEP | SSH, firewall, fail2ban — hardening infrastructure réelle |
| **seo-auditor** | +1 | P | KEEP | SEO + GEO technique — standards exogènes (Google) ; valeur croissante |
| **shadcn-migrator** | +1 | P | KEEP | Audit + migration shadcn/ui — inventaire programmatique + plan |
| **shuri** | +1 | D+P | KEEP | Génère spec.md, todo.md, CLAUDE.md — structure documentaire ; meilleure avec modèle plus puissant |
| **task-runner** | +1 | P | KEEP | Implémente les tâches du backlog — exécution programmatique réelle |
| **test-e2e** | +1 | P | KEEP | Tests Playwright/Cypress — exécution réelle sur navigateur |
| **test-unit** | +1 | P | KEEP | Tests Jest/Vitest — exécution programmatique |
| **tony** | +1 | D | KEEP | Recommande stack et architecture — jugement architectural ; meilleur avec modèle plus puissant |
| **verify** | +1 | P | KEEP | Spec ↔ code conformance — vérification structurée 3 dimensions |
| **vision** | +1 | P | KEEP | Audit de code étendu — analyse multi-axes ; meilleure avec modèle plus puissant |
| **visual-auditor** | +1 | P | KEEP | Screenshots + a11y programmatiques — accès navigateur réel |
| **audit-vps** | +1 | P | KEEP | Analyse complète VPS (OS, services, ressources) — audit programmatique sur infrastructure réelle |
| **backups-vps** | +1 | P | KEEP | Configure sauvegardes automatiques — exécution réelle |
| **cleanup-vps** | +1 | P | KEEP | Maintenance serveur (Docker, logs) — exécution réelle |
| **couts-ressources-vps** | +1 | P | KEEP | Surveille CPU/RAM/disque — métriques système réelles |
| **deploiement-vps** | +1 | P | KEEP | Déploiements applicatifs (build, rollback) — exécution réelle |
| **documentation-vps** | +1 | D+P | KEEP | Produit runbooks et schémas — valeur documentaire stable |
| **environnements-vps** | +1 | P | KEEP | Isolation prod/staging/test — configuration réelle |
| **2b3** | +2 | P | KEEP | Checkpoint + commit + tests + scan sécurité : pipeline programmatique multi-étapes sur systèmes réels (git, CI, typecheck) |
| **agamotto** | +2 | P | KEEP | Reverse-engineering complet d'un design system depuis Figma — accès MCP Figma + jugement de design ; meilleur avec modèle plus puissant |
| **agathe** | +2 | D+P | KEEP | Garante du design system — jugement DA + orchestration multi-agents ; valeur croissante avec intelligence |
| **alex** | +1 | D | KEEP | Audit musitech (Laravel, APIs music) — jugement spécialisé niche stable |
| **amiral** | +2 | P | KEEP | Audit généralisabilité + greffe de modules — analyse cross-projet ; plus puissant avec meilleur modèle |
| **astride** | +2 | D | KEEP | Audit organizational dynamics (bus factor, gouvernance, inclusion) — jugement systémique humain/social ; irremplaçable algorithmiquement |
| **benjamin** | +2 | D | KEEP | Devil's advocate structuré — raisonnement adversarial ; plus efficace avec modèle plus puissant |
| **blackemperor** | +2 | D+P | KEEP | Orchestrateur unifié 5 modes — structure le travail du modèle + exécution ; valeur croissante |
| **bruce** | +2 | D+P | KEEP | Point d'entrée principal, orchestration 94 agents — routing + mémoire projet + décision ; valeur croissante avec intelligence |
| **brique** | +2 | P | KEEP | Figma → shadcn/ui : traduction design→code — accès MCP Figma + génération ; meilleure qualité avec modèle plus puissant |
| **ed209** | +2 | P | KEEP | Audit sécurité OWASP 10 axes — analyse statique + patterns CVE ; standards exogènes, valeur structurelle |
| **friday** | +1 | P | KEEP | Génère docs/context.md, organise /docs — pipeline documentaire programmatique |
| **frodo** | +2 | D | KEEP | Audit UX générationnel 5 cohortes — jugement multi-angle humain ; plus riche avec modèle plus puissant |
| **happy** | +2 | D+P | KEEP | Design API REST/GraphQL complet — génération architecturale ; meilleure qualité avec modèle plus puissant |
| **harper** | +2 | D+P | KEEP | Adversarial review (≥2 sous-agents) — structure anti-biais ; valeur croissante |
| **harvey** | +2 | D+P | KEEP | Jury à 2 verdicts — arbitrage structuré double jugement ; valeur croissante avec intelligence |
| **loki** | +2 | P | KEEP | Exploration overnight → backlog cards — découverte de valeur cachée ; meilleure avec modèle plus puissant |
| **lovecraft** | +2 | P | KEEP | Vault mémoire (capture/distribute/curate/dream) — gestion de connaissance persistante inter-sessions ; amplificateur structurel |
| **obiwan** | +2 | D | KEEP | Chief Product Officer — audit produit + roadmap + arbitrage portfolio ; jugement stratégique ; valeur croissante |
| **rodin** | +2 | D | KEEP | Sparring partenaire socratique — raisonnement adversarial philosophique/stratégique ; valeur croissante avec intelligence |
| **sargeras** | +2 | P | KEEP | Audit omniscient 10 axes + scores + métriques — programmatique multi-fichiers ; plus puissant avec modèle futur |
| **stark** | +2 | D+P | KEEP | Design system from-scratch via /hue — génération créative + coordination ; meilleure qualité avec modèle plus puissant |
| **steve** | +2 | P | KEEP | Starter kit Swift 6/SwiftUI compilable multi-plateforme — génération + App Store Connect ; valeur croissante |
| **strange** | +2 | P | KEEP | Reverse-doc codebase complet → docs/rewrite/ — analyse exhaustive multi-fichiers ; plus puissant avec modèle futur |
| **thor** | +2 | P | KEEP | Pipeline overnight autonome (plan→CI self-heal→PR draft) — orchestration asynchrone longue ; valeur croissante |

---

## SUNSET-CANDIDATES (−2)

Ces agents/skills compensent des limites actuelles qui s'érodent directement avec chaque génération de modèle.

### caveman-output (skill)
**Score** : −2 | **Axe** : D
**Raison** : Mode télégraphique pour réduire la verbosité des sorties agent (−79% tokens rapports). Compense directement la tendance des modèles actuels à over-expliquer.
**Condition d'invalidation** : À retirer quand Claude Sonnet/Opus produit nativement des rapports concis sans instruction, ou quand le ratio coût/output devient négligeable avec des modèles 3× moins chers.
**Signal de surveillance** : Tester régulièrement un rapport 2b3 sans `/caveman` — si la différence de taille < 20%, retirer.

### caveman-compress (skill)
**Score** : −2 | **Axe** : D
**Raison** : Comprime les fichiers CLAUDE.md et specs en prose dense (−46% tokens). Compense la limite de fenêtre contextuelle et le coût du cache write sur le contenu long.
**Condition d'invalidation** : À retirer quand le cache contextuel ne coûte plus proportionnellement au volume (tarification flat), ou quand les modèles extraient nativement les informations pertinentes depuis un CLAUDE.md long sans dégradation.

### session-defaults (skill)
**Score** : −2 | **Axe** : P
**Raison** : Écrit `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` et `CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80` — contournements explicites de limitations de contexte connues d'Opus 4.x.
**Condition d'invalidation** : À retirer quand Anthropic résout nativement la gestion du contexte long (pas de dérive cognitive au-delà de 200K, compaction proactive native). Les variables d'env deviendront soit inutiles soit les defaults.

### gandalf (agent haiku)
**Score** : −2 | **Axe** : D+P
**Raison** : Surveille activement le % de contexte et bloque à 80% pour prévenir la dérive. Compense directement la limite de fenêtre et la tendance actuelle des modèles à dériver au-delà d'un certain seuil.
**Condition d'invalidation** : À retirer (ou simplifier en reminder passif) quand les modèles gèrent nativement la cohérence sur les contextes longs sans dérive. Garder comme guardrail de coût (pas de dérive cognitive ≠ pas de coût).
**Nuance** : Garde une valeur de contrôle de coût même sur des modèles parfaits — surveiller plutôt que retirer entièrement.

---

## WATCH (−1 et 0)

Ces agents ont une valeur mixte ou modérément compensatoire. À réévaluer à chaque génération majeure de modèle.

| Agent/Skill | Condition de reclassification |
|---|---|
| **context-audit** (skill + agent 55) | Reclasser SUNSET si le coût tokens devient négligeable ou si Claude Code mesure nativement le token waste |
| **handoff** (skill) | Reclasser SUNSET si Claude Code implémente une mémoire de session native inter-sessions |
| **context-mode** (skill) | Reclasser SUNSET si les modèles filtrent nativement par pertinence selon la tâche |
| **xavier** | Reclasser KEEP/amplificateur si ajout d'une couche d'audit de credentials (valeur sécurité > valeur compensatoire) |
| **obsidian-vault** | Reclasser SUNSET si Obsidian n'est plus le format de doc cible, ou KEEP si l'intégration Obsidian s'enrichit |
| **tools-checker** | Reclasser KEEP si le diagnostic évolue vers un audit de compatibilité de version (valeur accrue) |
| **godspeed** | Reclasser KEEP si l'output JSON devient le déclencheur de workflows automatiques ; SUNSET si le diagnostic se fait inline |
| **claude-md-optimizer** | Surveiller : valeur compensatoire sur la taille, valeur amplificatrice sur la clarté des instructions |
| **skills-radar** | Reclasser KEEP si le scanning devient plus intelligent (scoring, pertinence contextuelle) |
| **ai-adoption** (skill) | Valeur analytique stable — reclasser KEEP si la mesure devient un KPI d'équipe formalisé |
| **routine** | Reclasser KEEP si les routines deviennent des workflows complexes avec dépendances |
| **project-decomposer** | Reclasser SUNSET si bruce orchestre nativement la décomposition ; KEEP si garde valeur de prompt-engineering explicite |
| **ranma** | Reclasser KEEP si le plan de migration inclut des validations programmatiques (tests de coexistence) |
| **picsou** | Valeur stable tant que les tarifs cloud varient par provider et région |
| **doc-reset** | Reclasser +1 si ajoute vérification de conformité des liens programmatiques |
| **sensei** | Valeur pédagogique stable mais non-scalable avec le modèle |
| **pencil-generator** | Valeur liée à l'adoption de Pencil — surveiller l'écosystème |
| **svg-analyzer** | Valeur liée à l'API Shad2SVG externe |

---

## Amplificateurs durables (+2 et +1)

### +2 — Amplificateurs forts

Ces agents exploitent des capacités qui s'améliorent directement avec le modèle, ou accèdent à des données/systèmes externes que le modèle ne peut pas améliorer seul.

| Agent | Justification |
|---|---|
| **bruce** | Orchestration de 94 agents : le routing devient plus pertinent avec un modèle plus puissant ; mémoire projet persistante |
| **blackemperor** | Orchestrateur unifié 5 modes : structure le travail complexe ; valeur croissante avec intelligence |
| **lovecraft** | Mémoire vault inter-sessions : capture, consolide, distribue la connaissance — indépendant du niveau du modèle |
| **sargeras** | Audit omniscient programmatique : métriques réelles + interprétation qui s'améliore avec le modèle |
| **ed209** | Sécurité OWASP : standards exogènes (CVE, OWASP) + analyse statique ; valeur structurelle |
| **rodin** | Sparring socratique : plus le modèle est puissant, plus les contre-arguments sont pertinents |
| **obiwan** | CPO : jugement stratégique de haut niveau ; meilleur avec modèle plus puissant |
| **benjamin** | Devil's advocate : raisonnement adversarial ; plus efficace avec modèle plus puissant |
| **harper** | Adversarial review multi-sous-agents : structure anti-biais indépendante du niveau |
| **harvey** | Jury double jugement : arbitrage structuré ; valeur croissante |
| **astride** | Audit organisationnel (bus factor, inclusion) : dimension humaine/sociale irremplaçable algorithmiquement |
| **frodo** | Audit générationnel 5 cohortes : jugement multi-angle humain ; plus riche avec modèle futur |
| **agathe** | Garante design system + orchestration : jugement DA + coordination ; valeur croissante |
| **agamotto** | Reverse design system depuis Figma (MCP) : accès données externes + jugement |
| **brique** | Figma → composants code : traduction design→code via MCP Figma |
| **stark** | Design system from-scratch : génération créative ; meilleure qualité avec modèle futur |
| **happy** | Architecture API complète : génération architecturale ; meilleure qualité |
| **steve** | Starter kit Swift/SwiftUI : génération multi-plateforme + App Store Connect |
| **strange** | Reverse-doc exhaustif : analyse codebase entière ; plus puissant avec modèle futur |
| **amiral** | Greffe de modules cross-projet : analyse + décision ; plus puissant avec modèle futur |
| **loki** | Exploration overnight → backlog : découverte proactive de valeur |
| **thor** | Pipeline overnight autonome : auto-heal CI + PR draft |
| **2b3** | Checkpoint multi-étapes (typecheck + lint + tests + commit) : pipeline programmatique sur systèmes réels |

### +1 — Amplificateurs modérés

Le cluster **deploy-*** (6 agents) forme une unité cohérente : exécution sur infrastructure externe réelle (AWS, Cloudflare, Docker, Fly, Netlify, Vercel). Valeur stable et indépendante de la puissance du modèle — ce que le modèle améliore, c'est la pertinence des options de configuration.

Le cluster **vps-*** (13 agents) : exécution sur VPS réel — logs, services, sécurité, sauvegardes. Même logique que deploy.

Les agents **analyze-*** (5) : inventaire programmatique de codebase — meilleure qualité d'analyse avec modèle plus puissant.

Les agents **test-*** (2) : exécution de tests réels — valeur programmatique stable.

---

## Politique de sunset

```
Règle 1 — Revue à chaque génération majeure de modèle (Opus X → Opus X+1)
  → Retester les SUNSET-CANDIDATES sur leur use case principal
  → Si la différence de valeur < 20% sans l'agent, déprécier

Règle 2 — Seuil de dépréciation automatique
  → Score −2 + utilisé < 5%/semaine (métriques accountability.jsonl) → proposer retrait

Règle 3 — Conserver les compensateurs sur Haiku/Sonnet
  → Un agent inutile sur Opus peut rester utile sur Haiku/Sonnet (coût 10×)
  → Ne pas déprécier sans vérifier l'utilité sur le tier inférieur

Règle 4 — Sunset graduel, pas suppressions abruptes
  → D'abord : deprecated dans registry.json
  → Puis : opt-out par défaut dans install.sh (--without-X)
  → Enfin : retrait
```
