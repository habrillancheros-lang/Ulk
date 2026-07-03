---
title: Skills
description: Les skills opt-in qui étendent le Panthéon.
section: Référence
order: 2
---

# Skills

Au-delà des agents, Ulk intègre des **skills** — des capacités ciblées,
activables à la demande. Certaines sont bundlées, d'autres s'installent par
flag ou via `ulk skills update`.

## Essentielles

| Skill | Effet |
|-------|-------|
| `/symbols` | Navigation LSP TypeScript — −40 à −74 % de tokens sur les fichiers longs |
| `/caveman` | Mode output télégraphique — −79 % de tokens sur les rapports d'agents |
| `/context-audit` | Score de santé du contexte, 0 à 100 |

## Bundle optimisation de tokens

Plusieurs flags d'install se combinent pour réduire la consommation :

```bash
ulk install \
  --with-caveman-output-skill \
  --with-session-defaults \
  --with-context-mode
```

## Skills officielles Anthropic

Installées en global via `ulk skills update` et disponibles à tous les
agents : `docx`, `pdf`, `pptx`, `xlsx`, `frontend-design`, `mcp-builder`,
`skill-creator`, et d'autres.

## Découvrir

```bash
ulk skills list       # skills externes déclarées
ulk skills update     # récupérer / mettre à jour
```

Voir la page [Installer](/install/) pour les bundles les plus courants et
[Référence CLI](/docs/cli/) pour les commandes complètes.
