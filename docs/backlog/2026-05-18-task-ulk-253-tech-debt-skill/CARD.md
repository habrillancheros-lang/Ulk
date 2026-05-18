---
title: Intégrer ksimback/tech-debt-skill
type: task
status: todo
assigned: task-runner
description: Skill /tech-debt-audit — rapport dette technique avec citations file:line sur 9 dimensions, complémentaire à sargeras (45)
created: 2026-05-18
edited: 2026-05-18
links: []
priority: medium
effort: S
tags: [ulk, skills, community, audit]
---

# Intégrer ksimback/tech-debt-skill

**ULK-253** · [P2]

Intégrer la skill [`ksimback/tech-debt-skill`](https://github.com/ksimback/tech-debt-skill) (317⭐, MIT) — skill `/tech-debt-audit` qui produit un rapport de dette technique avec citations `file:line` obligatoires sur 9 dimensions.

## Dimensions auditées

Architecture · Consistance · Types · Tests · Deps · Perf · Erreurs · Sécurité · Docs

## Outils par stack

- TS: `knip` / `madge` / `npm audit`
- Rust: `cargo audit` / `cargo clippy`
- Python: `pip-audit` / `ruff`
- Go: `govulncheck`

## Fichiers à créer/modifier

- [ ] `framework/community-skills/tech-debt/SKILL.md` — copier depuis https://raw.githubusercontent.com/ksimback/tech-debt-skill/main/SKILL.md
- [ ] `framework/cli/` — ajouter module `tech-debt-skill` (`--with-tech-debt-skill`)
- [ ] `.claude/rules/install-reference.md` — entrée Community Skills
- [ ] `CLAUDE.md` — mention § Community Skills

## Critères de done

- [ ] SKILL.md copié et installé dans `~/.claude/skills/tech-debt-audit/`
- [ ] Flag `--with-tech-debt-skill` fonctionnel dans install.sh/ulk install
- [ ] Invocation `/tech-debt-audit` testée sur le repo ulk
- [ ] Mention dans install-reference.md + CLAUDE.md
- [ ] Hint d'invocation ajouté dans sargeras (45)
