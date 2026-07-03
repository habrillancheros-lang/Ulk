---
title: Astrid — Redéfinition périmètre humain + invocation agents analyse
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Recentrer Astrid sur les compétences humaines non techniques (friction UX, churn, désalignement produit) et lui donner la capacité d'invoquer les agents analyse UX
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: M
tags: [ulk, agents, astrid, ux, human]
---

# Astrid — Redéfinition périmètre humain + invocation agents analyse

**ULK-261** · [P2]

Recentrer clairement l'agent Astrid sur les compétences humaines et non techniques.

## Périmètre redéfini

**Ce qu'Astrid détecte** :
- Frustration utilisateur/client
- Friction UX et manque de clarté
- Désalignement entre le produit et les attentes
- Analyse des zones de clientèle
- Signaux de churn ou d'incompréhension

**Ce qu'Astrid ne touche pas** : la technique.

## Invocations à ajouter

Frontmatter `invokes:` avec :
- Frodo (62) — audit générationnel
- Agents SEO/a11y
- Tout agent d'analyse UX/utilisateur disponible

Section "Quand invoquer quel agent" avec critères de déclenchement.

## Fichiers à modifier

- [ ] `framework/agents/specials/` ou dossier agent Astrid — ajouter `invokes:` frontmatter
- [ ] Corps de l'agent — section "Quand invoquer quel agent"
- [ ] `CLAUDE.md` § Agent System si Astrid y est référencée
- [ ] Registry régénéré

## Critères de done

- [ ] Frontmatter `invokes:` ajouté avec les bons agents
- [ ] Section "Quand invoquer quel agent" dans le corps
- [ ] Périmètre "non technique" clarifié dans la description
- [ ] Registry régénéré
- [ ] CLAUDE.md mis à jour si nécessaire
