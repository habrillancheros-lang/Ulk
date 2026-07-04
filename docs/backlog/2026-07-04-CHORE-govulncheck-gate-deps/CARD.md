---
title: Câbler govulncheck + gate deps (7 vulns Dependabot non gated)
type: chore
status: todo
assigned: task-runner
description: Finding P1 sécurité du sargeras 2026-07-04 (Sécu 8/10, −0.5) — aucun scan de dépendances automatisé depuis la suppression du CI. 7 vulns Dependabot connues (6 moderate, 1 low, signalées depuis le 2026-06-24) sans gate. Câbler govulncheck (Go) + npm audit (workspaces TS) dans le pre-push ou le CI selon la décision de la carte CI.
created: 2026-07-04
edited: 2026-07-04
links:
  - "[[2026-07-04-CHORE-ci-minimal-ou-full-local-formalise]]"
priority: high
effort: S
tags: [securite, deps, govulncheck, dependabot, sargeras]
---

# govulncheck + gate deps

Source : `docs/audits/sargeras-2026-07-04.md` § 3 Sécurité (P1).

## Périmètre

- [ ] `govulncheck ./...` sur `framework/cli/` — câblé dans le gate retenu par la
      carte CI (pre-push full-local ou test.yml cloud)
- [ ] `npm audit --audit-level=moderate` sur les workspaces TS (ou équivalent)
- [ ] Triager les 7 vulns Dependabot existantes : fix, bump ou acceptation motivée
      (https://github.com/izo/Ulk/security/dependabot)

## Critères de done

- [ ] Gate deps actif et démontré (une vuln simulée bloque)
- [ ] 0 vuln Dependabot non triée
- [ ] Dépend de la décision A/B de [[2026-07-04-CHORE-ci-minimal-ou-full-local-formalise]]
