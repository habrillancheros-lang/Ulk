---
title: "ulk - User Stories"
type: spec
category: rewrite
date: 2026-03-25
status: active
author: strange
tags:
  - user-stories
  - specification
  - epics
  - fonctionnel
  - couverture
source: code-analysis
updated: 2026-03-25
---

# ulk - User Stories

## Epic 1 : Installation

### US-1.1 : Installation distante one-liner

**En tant que** developpeur decouvrant ulk,
**Je veux** installer le toolkit avec une seule commande curl,
**Afin de** commencer a utiliser les agents sans cloner le depot.

**Criteres d'acceptation** :
- [ ] `curl -fsSL https://raw.githubusercontent.com/izo/ulk/main/install-remote.sh | bash` installe les commandes custom
- [ ] Les agents sont disponibles via `/ulk:agents:*` apres installation
- [ ] Un message de confirmation indique le nombre d'agents installes
- [ ] Aucune dependance externe n'est requise (hors Claude Code, Git, Bash)

**Statut** : Implemente

### US-1.2 : Installation locale avec options

**En tant que** developpeur avance,
**Je veux** installer ulk localement avec des options granulaires,
**Afin de** choisir exactement quels composants activer.

**Criteres d'acceptation** :
- [ ] `./install.sh` installe les agents de base via symlinks
- [ ] `--global` installe globalement
- [ ] `--with-vps` ajoute les 17 agents VPS
- [ ] `--with-teams` active les Agent Teams
- [ ] `--with-community-skills` installe les skills communautaires
- [ ] Les 7 subagents avec memoire sont installes dans `~/.claude/agents/`

**Statut** : Implemente

### US-1.3 : Verification de l'installation

**En tant que** utilisateur,
**Je veux** verifier que mon installation est complete et fonctionnelle,
**Afin de** diagnostiquer rapidement les problemes.

**Criteres d'acceptation** :
- [ ] `./install.sh --check-tools` affiche les CLI et Skills disponibles
- [ ] `./install.sh --verify` effectue un diagnostic complet
- [ ] `./tools/check-tools.sh` verifie les outils independamment
- [ ] Les outils manquants sont clairement identifies avec instructions

**Statut** : Implemente

### US-1.4 : Desinstallation propre

**En tant que** utilisateur,
**Je veux** desinstaller ulk completement,
**Afin de** ne laisser aucun residu sur ma machine.

**Criteres d'acceptation** :
- [ ] `./uninstall.sh` supprime tous les agents et skills
- [ ] `--dry-run` simule sans supprimer
- [ ] `--force` supprime sans confirmation
- [ ] Les subagents dans `~/.claude/agents/` sont aussi supprimes

**Statut** : Implemente

### US-1.5 : Mise a jour

**En tant que** utilisateur existant,
**Je veux** mettre a jour ulk simplement,
**Afin de** beneficier des derniers agents et corrections.

**Criteres d'acceptation** :
- [ ] `git pull && ./install.sh` suffit pour mettre a jour
- [ ] Les nouvelles commandes sont ajoutees
- [ ] Les commandes supprimees sont nettoyees
- [ ] La memoire persistante des agents est preservee

**Statut** : Implemente

---

## Epic 2 : Orchestration projet

### US-2.1 : Demarrage automatique avec Bruce

**En tant que** developpeur,
**Je veux** que Bruce detecte automatiquement l'etat de mon projet,
**Afin de** demarrer sans configuration manuelle.

**Criteres d'acceptation** :
- [ ] `bruce` ou `/ulk:agents:bruce` lance le diagnostic Godspeed
- [ ] Bruce propose l'action la plus pertinente selon le contexte
- [ ] Le stack technique est detecte automatiquement
- [ ] L'etat des taches en cours est resume

**Statut** : Implemente

### US-2.2 : Commandes rapides

**En tant que** developpeur en session,
**Je veux** utiliser des raccourcis simples (go, next, fix, etc.),
**Afin de** ne pas quitter mon flux de travail.

**Criteres d'acceptation** :
- [ ] `go` lance l'action la plus logique
- [ ] `next` passe a la tache suivante
- [ ] `fix` lance Robocop
- [ ] `status` relance le diagnostic
- [ ] `audit` et `audit all` lancent les audits
- [ ] `review` lance la revue Blackemperor
- [ ] `ship` lance le mode livraison

**Statut** : Implemente

### US-2.3 : Memoire inter-sessions

**En tant que** developpeur travaillant sur plusieurs sessions,
**Je veux** que Bruce retienne le contexte entre les sessions,
**Afin de** reprendre mon travail sans tout reexpliquer.

**Criteres d'acceptation** :
- [ ] Bruce persiste l'etat du projet dans `~/.claude/agent-memory-local/bruce/`
- [ ] Le stack, la derniere tache et les preferences sont retrouves
- [ ] Le cache Godspeed expire sur nouveau commit
- [ ] 7 agents au total disposent de memoire persistante

**Statut** : Implemente

### US-2.4 : Orchestration multi-mode (Blackemperor)

**En tant que** developpeur sur un projet mature,
**Je veux** basculer entre les modes audit, legacy, release et ship,
**Afin de** adapter l'orchestration a la phase du projet.

**Criteres d'acceptation** :
- [ ] Mode audit : audits multi-dimensionnels approfondis
- [ ] Mode legacy : analyse et plan de modernisation
- [ ] Mode release : preparation changelog, version, deploy
- [ ] Mode ship : pipeline complet tests-review-deploy

**Statut** : Implemente

---

## Epic 3 : Documentation

### US-3.1 : Generation de specification

**En tant que** developpeur demarrant un projet,
**Je veux** generer automatiquement une spec depuis le code,
**Afin d'** avoir une base documentaire sans ecriture manuelle.

**Criteres d'acceptation** :
- [ ] Shuri genere `docs/spec.md` a partir de l'analyse du code
- [ ] La spec couvre l'architecture, les fonctionnalites et les dependances
- [ ] Le format est structure et lisible

**Statut** : Implemente

### US-3.2 : Generation de todo Kanban

**En tant que** developpeur,
**Je veux** un fichier todo.md au format Kanban,
**Afin de** suivre mes taches directement dans le depot.

**Criteres d'acceptation** :
- [ ] Shuri genere `docs/todo.md` au format Monoboard Kanban
- [ ] Les taches sont categorisees et priorisees
- [ ] Le Task Runner peut lire et mettre a jour ce fichier

**Statut** : Implemente

### US-3.3 : Reverse documentation

**En tant que** developpeur reprenant un projet existant,
**Je veux** generer la documentation a partir du code,
**Afin de** comprendre un projet sans documentation.

**Criteres d'acceptation** :
- [ ] Strange analyse le code et genere documentation technique
- [ ] Les user stories sont extraites du comportement du code
- [ ] Les guides utilisateur sont produits
- [ ] Strange detecte les changements via suivi de commits

**Statut** : Implemente

### US-3.4 : Gestion documentaire (Friday)

**En tant que** developpeur,
**Je veux** un gestionnaire de documentation centralise,
**Afin de** maintenir la coherence de ma documentation.

**Criteres d'acceptation** :
- [ ] Friday genere et met a jour le contexte projet
- [ ] Les fichiers de documentation sont synchronises
- [ ] Le CLAUDE.md est maintenu a jour

**Statut** : Implemente

### US-3.5 : Generation de documentation unifiee

**En tant que** mainteneur,
**Je veux** generer un fichier ulk.md unifie,
**Afin de** publier une reference complete du toolkit.

**Criteres d'acceptation** :
- [ ] `node cheatheet/generate-unified-docs.js` produit ulk.md
- [ ] Le site peut etre servi localement via `./serve.sh`
- [ ] Le deploy GitHub Pages est automatique sur push main

**Statut** : Implemente

---

## Epic 4 : Audit qualite

### US-4.1 : Audit 8 dimensions

**En tant que** developpeur soucieux de la qualite,
**Je veux** auditer mon code sur 8 dimensions,
**Afin d'** identifier les axes d'amelioration.

**Criteres d'acceptation** :
- [ ] Vision audite : architecture, performance, securite, maintenabilite, accessibilite, tests, documentation, simplification
- [ ] Chaque dimension produit un rapport avec recommandations
- [ ] `audit all` lance les audits en parallele

**Statut** : Implemente

### US-4.2 : Correction automatique d'erreurs

**En tant que** developpeur,
**Je veux** que les erreurs detectees soient corrigees automatiquement,
**Afin de** gagner du temps sur le debug.

**Criteres d'acceptation** :
- [ ] Robocop detecte erreurs de build, lint, tests et runtime
- [ ] Les corrections sont proposees et appliquees
- [ ] Le modele Opus est utilise pour les cas complexes

**Statut** : Implemente

### US-4.3 : Revue de completude

**En tant que** developpeur avant release,
**Je veux** une revue de completude de mon projet,
**Afin de** ne rien oublier avant la livraison.

**Criteres d'acceptation** :
- [ ] Blackemperor en mode review verifie la completude
- [ ] Les manques sont listes avec priorite
- [ ] Un plan d'action est propose

**Statut** : Implemente

---

## Epic 5 : Erreurs et Debug

### US-5.1 : Detection proactive d'erreurs

**En tant que** developpeur,
**Je veux** que les erreurs soient detectees avant que je les remarque,
**Afin de** corriger plus vite.

**Criteres d'acceptation** :
- [ ] Robocop scan les erreurs de build, lint et tests
- [ ] Les erreurs sont categorisees par severite
- [ ] Les corrections sont proposees automatiquement

**Statut** : Implemente

### US-5.2 : Diagnostic de l'installation

**En tant que** utilisateur rencontrant un probleme,
**Je veux** un outil de diagnostic complet,
**Afin d'** identifier la source du probleme.

**Criteres d'acceptation** :
- [ ] `./install.sh --verify` verifie agents, skills, CLI, memoire
- [ ] Les problemes sont clairement identifies
- [ ] Des solutions sont proposees pour chaque probleme

**Statut** : Implemente

---

## Epic 6 : Externe (Notion / Linear)

### US-6.1 : Import/Export Notion

**En tant que** chef de projet,
**Je veux** synchroniser mes specs entre le depot et Notion,
**Afin de** travailler dans l'outil de mon choix.

**Criteres d'acceptation** :
- [ ] Bifrost importe des specs depuis Notion
- [ ] Bifrost exporte la documentation vers Notion
- [ ] Un QA de coherence verifie la synchronisation

**Statut** : Implemente

### US-6.2 : Synchronisation Linear

**En tant que** chef de projet utilisant Linear,
**Je veux** synchroniser les taches entre todo.md et Linear,
**Afin de** garder un suivi unifie.

**Criteres d'acceptation** :
- [ ] Brigitte synchronise bidirectionnellement avec Linear
- [ ] Les statuts sont mis a jour dans les deux sens
- [ ] Les nouvelles taches sont creees automatiquement

**Statut** : Implemente

---

## Epic 7 : Frontend

### US-7.1 : Creation de composants UI

**En tant que** developpeur frontend,
**Je veux** generer des composants UI depuis un design,
**Afin d'** accelerer le developpement d'interfaces.

**Criteres d'acceptation** :
- [ ] L'agent brique cree des composants conformes au design
- [ ] Les composants suivent les conventions du projet
- [ ] L'integration avec Figma MCP et Pencil MCP est operationnelle

**Statut** : Implemente

### US-7.2 : QA frontend

**En tant que** developpeur frontend,
**Je veux** un audit qualite specifique au frontend,
**Afin de** garantir accessibilite, performance et coherence visuelle.

**Criteres d'acceptation** :
- [ ] L'agent qa verifie accessibilite, performance, responsive
- [ ] L'agent visual effectue des tests visuels
- [ ] Les rapports sont actionables

**Statut** : Implemente

### US-7.3 : Interfaces d'administration

**En tant que** developpeur,
**Je veux** generer des interfaces backoffice,
**Afin de** produire rapidement des CRUD et dashboards.

**Criteres d'acceptation** :
- [ ] L'agent backoffice genere des interfaces d'admin
- [ ] Les formulaires CRUD sont fonctionnels
- [ ] Le design est coherent avec le reste du projet

**Statut** : Implemente

---

## Epic 8 : Deploy

### US-8.1 : Deploiement multi-plateforme

**En tant que** developpeur,
**Je veux** deployer sur differentes plateformes via un agent unifie,
**Afin de** ne pas memoriser les commandes specifiques a chaque plateforme.

**Criteres d'acceptation** :
- [ ] Agents disponibles pour Vercel, Netlify, Cloudflare, Docker, AWS
- [ ] Le skill `ulk-deploy-vercel` remplace le MCP Vercel
- [ ] La preference CLI > MCP est respectee

**Statut** : Implemente

### US-8.2 : Deploiement GitHub Pages

**En tant que** mainteneur du site de documentation,
**Je veux** un deploiement automatique du site,
**Afin de** publier sans intervention manuelle.

**Criteres d'acceptation** :
- [ ] Le workflow `.github/workflows/deploy.yml` deploie sur push main
- [ ] Un cron hebdomadaire (dimanche minuit UTC) relance le deploy
- [ ] Le site est accessible sur `https://izo.github.io/ulk/`

**Statut** : Implemente

---

## Epic 9 : Migration

### US-9.1 : Planification de migration

**En tant que** developpeur reprenant un projet legacy,
**Je veux** un plan de migration structure,
**Afin de** moderniser le projet en minimisant les risques.

**Criteres d'acceptation** :
- [ ] Ranma analyse le code existant et identifie les points de migration
- [ ] Un plan etape par etape est produit
- [ ] Les risques sont evalues pour chaque etape
- [ ] Un calendrier est propose

**Statut** : Implemente

### US-9.2 : Analyse de stack specifique

**En tant que** developpeur,
**Je veux** une analyse specialisee pour mon framework,
**Afin d'** obtenir des recommandations adaptees.

**Criteres d'acceptation** :
- [ ] Analyseurs disponibles : Astro, Next.js, Nuxt, SPIP, SwiftUI
- [ ] Chaque analyseur connait les conventions du framework
- [ ] Les recommandations sont specifiques et actionnables

**Statut** : Implemente

---

## Epic 10 : Apprentissage

### US-10.1 : Mode apprentissage

**En tant que** developpeur junior ou decouvrant un nouveau stack,
**Je veux** un mode pedagogique qui m'explique les choix,
**Afin d'** apprendre en travaillant.

**Criteres d'acceptation** :
- [ ] Sensei explique chaque decision technique
- [ ] Les alternatives sont presentees avec leurs compromis
- [ ] Le niveau s'adapte a l'utilisateur

**Statut** : Implemente

### US-10.2 : Estimation de couts

**En tant que** chef de projet,
**Je veux** estimer les couts d'hebergement de mon projet,
**Afin de** budgeter correctement.

**Criteres d'acceptation** :
- [ ] Picsou analyse le projet et estime les couts
- [ ] Plusieurs scenarios (dev, staging, prod) sont proposes
- [ ] Les couts sont detailles par service

**Statut** : Implemente

---

## Epic 11 : Contexte et Session

### US-11.1 : Surveillance du contexte

**En tant que** utilisateur de Claude Code,
**Je veux** etre prevenu quand mon contexte approche la saturation,
**Afin de** sauvegarder mon etat avant degradation.

**Criteres d'acceptation** :
- [ ] Gandalf surveille le pourcentage de contexte
- [ ] Une alerte est emise a 40% de contexte
- [ ] `gandalf save` guide la persistance de l'etat
- [ ] `gandalf status` donne une evaluation rapide

**Statut** : Implemente

### US-11.2 : Checkpoint de session

**En tant que** developpeur finissant une session,
**Je veux** sauvegarder l'etat complet de ma session,
**Afin de** reprendre exactement ou j'en etais.

**Criteres d'acceptation** :
- [ ] 2b3 persiste les problemes recurrents
- [ ] Le taux de reussite des simplifications est suivi
- [ ] L'etat est stocke dans `~/.claude/agent-memory-local/2b3/`

**Statut** : Implemente

### US-11.3 : Protocole de contexte entre agents

**En tant que** systeme d'agents,
**Je veux** que les orchestrateurs passent le contexte aux sous-agents,
**Afin d'** economiser 3-10K tokens par agent.

**Criteres d'acceptation** :
- [ ] Bruce et Blackemperor transmettent des blocs `CONTEXTE PROJET:`
- [ ] Les sous-agents evitent la reconnaissance redondante
- [ ] L'economie de tokens est mesurable

**Statut** : Implemente

---

## Epic 12 : App native macOS

### US-12.1 : Application SwiftUI

**En tant que** utilisateur macOS,
**Je veux** une application native pour piloter ulk,
**Afin d'** avoir une interface graphique.

**Criteres d'acceptation** :
- [ ] L'app SwiftUI est definie dans `packages/apple`
- [ ] Les schemas JSON dans `schemas/` assurent l'echange JS <-> Swift
- [ ] L'agent Steve gere les decisions API et la configuration

**Statut** : Prevu

### US-12.2 : Dashboard de suivi

**En tant que** chef de projet,
**Je veux** un tableau de bord unifie de mes projets,
**Afin de** suivre l'avancement sans ouvrir le terminal.

**Criteres d'acceptation** :
- [ ] Le package `status-board` fournit un dashboard
- [ ] Les donnees des agents sont agregees
- [ ] L'etat des taches est visible en temps reel

**Statut** : Partiel

---

## Matrice de couverture

| Epic | Code | Tests | Doc | Statut |
|------|------|-------|-----|--------|
| 1. Installation | Oui | Manuel | Oui | Implemente |
| 2. Orchestration projet | Oui | Manuel | Oui | Implemente |
| 3. Documentation | Oui | Manuel | Oui | Implemente |
| 4. Audit qualite | Oui | Manuel | Oui | Implemente |
| 5. Erreurs/Debug | Oui | Manuel | Oui | Implemente |
| 6. Externe (Notion/Linear) | Oui | Manuel | Partiel | Implemente |
| 7. Frontend | Oui | Manuel | Partiel | Implemente |
| 8. Deploy | Oui | Manuel | Oui | Implemente |
| 9. Migration | Oui | Manuel | Partiel | Implemente |
| 10. Apprentissage | Oui | Non | Partiel | Implemente |
| 11. Contexte/Session | Oui | Manuel | Oui | Implemente |
| 12. App native macOS | Partiel | Non | Partiel | Prevu |

### Legende

- **Code** : Implementation presente dans le depot
- **Tests** : Couverture de tests (Manuel = valide par usage, non automatise)
- **Doc** : Documentation disponible (dans CLAUDE.md, agents/*.md, ou site/)
- **Statut** : Implemente / Partiel / Prevu

### Resume

- **User stories totales** : 24
- **Implementees** : 22 (92%)
- **Partielles** : 1 (4%)
- **Prevues** : 1 (4%)
- **Epics couverts** : 12
- **Tests automatises** : 0 (validation manuelle par usage agent)
