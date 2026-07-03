---
title: Investiguer getskillify.dev + wevm curl.md
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Évaluer getskillify.dev (SKILL.md generator via Jina AI) et wevm curl.md (URL→Markdown) — deux outils complémentaires à defuddle
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, skills, authoring, token-efficiency, cli]
---

# Investiguer getskillify.dev + wevm curl.md

**ULK-279**

Évaluer deux outils complémentaires à `defuddle` dans le pipeline skill authoring ulk :

1. **[getskillify.dev](https://getskillify.dev)** — outil browser statique qui génère un `SKILL.md` complet (frontmatter + patterns + pitfalls) depuis une URL via Jina AI + provider API key in-browser ; aucun backend, aucun log ; synergie directe avec le pipeline skill authoring ulk (peut accélérer la création des 85+ skills communautaires).

2. **wevm/curl.md** — convertit des sites web en Markdown optimisé pour LLMs (réduction tokens) ; CLI `curl` + SDK + interface browser ; complémentaire à `defuddle` (même niche, angles différents — évaluer overlap et cas d'usage distincts).

## Critères de done

- [ ] Test de getskillify.dev sur 2-3 URLs de skill existantes
- [ ] Test de curl.md sur 3-5 URLs
- [ ] Évaluation de l'overlap avec defuddle + cas d'usage distincts documentés
- [ ] Verdict ADOPT / ADOPT-CONDITIONAL / NO-GO pour chaque outil
- [ ] Si ADOPT curl.md : ajouté registry + flag install.sh
- [ ] Si ADOPT getskillify : mention dans agents-authoring.md + workflow skill creation
- [ ] Spike dans `docs/research/`
