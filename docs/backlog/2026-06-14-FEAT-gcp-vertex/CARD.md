---
title: Intégration GCP / Vertex AI — skills, MCP Toolbox, protocoles
type: feature
status: done
completed: 2026-06-21
assigned: tony
description: Ancrer ulk dans l'écosystème GCP — skills google/skills au registry, MCP Toolbox for Databases documenté, Developer Knowledge MCP protocolisé
created: 2026-06-14
edited: 2026-06-14
links:
  - "[[2026-06-14-milestone-v7]]"
  - "[[2026-06-14-FEAT-multi-llm-v2]]"
depends_on: 2026-06-14-FEAT-multi-llm-v2
priority: medium
effort: M
tags: [ulk, v7, gcp, vertex-ai, skills, mcp, bigquery]
spec: gcp-vertex
---

# Intégration GCP / Vertex AI — skills, MCP Toolbox, protocoles

> Outiller ulk pour les projets hébergés sur GCP : skills officielles Google,
> MCP Toolbox for Databases pour BigQuery/Firestore/Cloud SQL, et documentation
> du Developer Knowledge MCP comme stratégie anti-hallucination sur les API Google.

## Contexte

Talk Ivan Nardini (Code w/ Claude 2026) : Google adopte SKILL.md + MCP comme standards.
`github.com/google/skills` (Apache-2.0, 20 skills) est installable via `npx skills add`.
Le MCP Toolbox (googleapis/mcp-toolbox) connecte agents et bases GCP sans code glue.
Aucun agent ulk ne cible GCP aujourd'hui — trou réel.

## Scope

### Skills google/skills → registry
- Ajouter l'entrée `google-cloud-skills` dans `framework/skills-sources.json`
- 20 slugs (Cloud Basics, Agent Platform, Recettes IAM/réseau, Well-Architected Framework)
- Cherry-pick par slug : `npx skills add google/skills --skill <slug>`
- Documenter dans `install-reference.md` § Skills externes (pas de flag `--with-`)

### MCP Toolbox for Databases
- Documenter `googleapis/mcp-toolbox` dans `_shared/` (protocole ou note)
- Sources supportées : BigQuery, Firestore, AlloyDB, Cloud SQL, Spanner, Looker
- Connexion via ADC (cohérent avec la carte Multi-LLM v2)
- Candidat MCP-only (pas de CLI équivalent)

### Developer Knowledge MCP
- Documenter `developers.google.com/knowledge/mcp` comme stratégie anti-hallucination
- Ancre l'agent sur la doc Google à jour (Cloud, Firebase, Android, SecOps)
- Ajouter une note dans `_shared/multi-provider-protocol.md` § GCP

### Hints agents
- Ajouter hints GCP dans `tony (50)` (arbitrage cloud), `picsou (56)` (waf-cost-optimization), `ed209 (52)` (waf-security)

## Tâches

- [ ] Ajouter `google-cloud-skills` à `framework/skills-sources.json`
- [ ] Documenter MCP Toolbox dans `framework/agents/_shared/gcp-protocol.md`
- [ ] Documenter Developer Knowledge MCP dans `_shared/multi-provider-protocol.md`
- [ ] Ajouter section GCP dans `install-reference.md`
- [ ] Ajouter hints agents (tony, picsou, ed209)
- [ ] Régénérer `registry.md` si des agents sont modifiés

## Critères de done

- [ ] `ulk skills list` montre les 20 slugs google-cloud-skills
- [ ] `_shared/gcp-protocol.md` créé (MCP Toolbox + Developer Knowledge MCP)
- [ ] Hints GCP présents dans 3 agents minimum
- [ ] `install-reference.md` à jour
