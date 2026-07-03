---
title: Investiguer wevm/curl.md
type: task
status: done
completed: 2026-05-23
assigned: task-runner
description: Évaluer curl.md (wevm) — URL→Markdown optimisé pour agents, service public gratuit
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, tooling, token-efficiency, cli]
---

# Investiguer wevm/curl.md

Investiguer [`wevm/curl.md`](https://github.com/wevm/curl.md) — CLI qui convertit des URLs en Markdown optimisé pour LLMs. Service public gratuit, pas d'API key, complémentaire à `defuddle`.

## Critères de done

- [ ] Spike réalisé (install, test sur 3-5 URLs)
- [ ] Verdict ADOPT / ADOPT-CONDITIONAL / NO-GO documenté
- [ ] Si ADOPT : ajouté au registry `framework/tools/cli-registry.json` + flag install.sh si pertinent
- [ ] Spike enregistré dans `docs/research/`
