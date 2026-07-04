---
title: "VPS-Pipeline — fusion des 17 agents VPS ULK"
type: spec
status: todo
issue: 259
assigned: Mathieu Drouet
description: 1 skill Hermes qui remplace les 17 agents VPS ULK (audit, sécurité, Docker, deploy, monitoring, backups…). Hermes possède déjà hostinger-vps-optimizer (~80%) — ce card structure et complète les 20% manquants.
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: high
effort: M
tags: [hermes, ulk, transposition, skill, vps, ops, hostinger]
---

# VPS-Pipeline — fusion des 17 agents VPS ULK

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P1
**Source ULK** : 17 agents VPS (orchestrateur-vps, audit-vps, securite-vps, reseau-vps, docker-vps, deploiement-vps, cicd-vps, monitoring-vps, backups-vps, couts-ressources-vps, incidents-vps, migration-vps, documentation-vps, compliance-vps, cleanup-vps, environnements-vps, installateur-vps) · **Cible Hermes** : skill `vps-pipeline` (`skills/devops/vps-pipeline/SKILL.md`)

Les 17 agents VPS d'ULK forment un pipeline de maintenance complet pour un VPS Linux. Chez Hermes, la granularité "1 agent = 1 responsabilité" n'est pas nécessaire : **1 seule skill paramétrable** couvre l'ensemble, avec un flag `--mode` pour sélectionner la phase. Hermes possède déjà `hostinger-vps-optimizer` qui couvre ~80% du besoin (audit, sécurité de base, Docker, monitoring). Ce card structure les 20% manquants (CI/CD, backups, coûts, migration, compliance) et documente la coexistence avec `hostinger-vps-optimizer`.

**Fusion volontaire** : 17 agents → 1 skill. La granularité ULK était justifiée par la composition d'agents ; Hermes n'en a pas besoin — un prompt paramétrable suffit.

## Ce qui se transpose proprement
- L'inventaire des 17 responsabilités est exhaustif : tout reste pertinent pour un VPS Hostinger
- Les modes `audit` / `secure` / `docker` / `deploy` / `monitor` / `backup` couvrent les 5 opérations quotidiennes de Mathieu
- Le VPS Hostinger est Linux (Ubuntu/Debian) : toutes les commandes shell des agents ULK sont directement réutilisables
- Le cron Hermes natif remplace `/schedule` d'ULK pour les tâches récurrentes (backup daily, monitoring hourly)

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: vps-pipeline
description: "Pipeline maintenance VPS Hostinger : audit, sécurité, Docker, déploiement, monitoring, backups — en une skill paramétrable par --mode."
version: 1.0.0
platforms: [linux]
metadata:
  hermes:
    tags: [vps, ops, hostinger, docker, deploy, backup, monitoring, security, cicd]
    related_skills: [diagnostic, fix-errors, routine-builder, project-audit]
---
```
- **delegate_task** : oui — les modes lourds (`migrate`, `compliance`) peuvent déléguer à `project-audit` pour la phase rapport
- **cron** : oui — brancher via `routine-builder` : backup daily 3h, monitoring check every 15min, audit mensuel
- **Vault** : écrit les rapports dans `04_DEV/vps/<date>-<mode>.md` ; logs incidents dans `07_Hermes/incidents/`
- **Modèle conseillé** : sonnet par défaut ; haiku pour les checks monitoring (lecture seule) ; opus uniquement pour `--mode migrate` (décision irréversible)

## Modes (`--mode`)
| Mode | Couverture agents ULK | Fréquence recommandée |
|------|----------------------|----------------------|
| `audit` | audit-vps, compliance-vps | mensuel |
| `secure` | securite-vps, reseau-vps | hebdomadaire |
| `docker` | docker-vps, environnements-vps | à la demande |
| `deploy` | deploiement-vps, cicd-vps | à la demande |
| `monitor` | monitoring-vps, couts-ressources-vps | horaire |
| `backup` | backups-vps | quotidien |
| `cleanup` | cleanup-vps | mensuel |
| `migrate` | migration-vps, installateur-vps | ponctuel |
| `docs` | documentation-vps | après chaque opération majeure |

## Étapes
1. Auditer `hostinger-vps-optimizer` existant : lister ce qu'il couvre déjà et ce qui manque
2. Écrire `skills/devops/vps-pipeline/SKILL.md` avec le dispatch par `--mode`
3. Implémenter les 9 modes (réutiliser les scripts shell des agents ULK — ils sont dans `framework/agents/`)
4. Brancher les 3 crons via `routine-builder` : backup, monitor, audit
5. Définir le format de rapport vault par mode (`04_DEV/vps/<date>-<mode>.md`)
6. Documenter la coexistence avec `hostinger-vps-optimizer` (quoi garder, quoi remplacer, quoi déléguer)
7. Tester sur le VPS Hostinger réel : `--mode audit` en premier (read-only)

## Critères d'acceptation
- [ ] Les 9 modes sont implémentés et documentés avec des exemples d'invocation
- [ ] Le gap `hostinger-vps-optimizer` est documenté : liste des overlaps et des compléments
- [ ] Les 3 crons (backup, monitor, audit) sont configurés via `routine-builder` et actifs
- [ ] Chaque mode écrit son rapport dans le vault au bon emplacement
- [ ] `--mode migrate` demande confirmation explicite avant toute action destructive
- [ ] La skill fonctionne en mode `--dry-run` pour audit sans modification

## Pièges
- 17 agents → 1 skill : ne pas copier-coller 17 prompts en série — structurer un seul prompt dispatcher avec le mode en variable
- `hostinger-vps-optimizer` a peut-être des conventions Hermes différentes des agents ULK — lire son SKILL.md avant d'écrire pour éviter les conflits de nommage
- Le mode `monitor` en cron toutes les 15 min peut saturer les logs vault — implémenter une rotation ou un seuil d'écriture (ne pas logguer si tout est vert)
- Les opérations réseau (`secure`, `reseau`) nécessitent des clés SSH disponibles dans l'environnement Hermes — documenter le prérequis d'auth
