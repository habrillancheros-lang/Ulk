---
name: ulk-find-skill
description: "Find and install community skills from skills.sh or antigravity-awesome-skills. Use when looking for a skill for a specific task, framework, or workflow."
---

# Skill Discovery

## Recherche via npx skills (Vercel ecosystem)
```bash
# Chercher dans un repo
npx skills add vercel-labs/agent-skills --list
npx skills add anthropics/skills --list

# Installer un skill spécifique
npx skills add vercel-labs/agent-skills --skill frontend-design -a claude-code -g -y

# Installer un skill depuis n'importe quel repo GitHub
npx skills add <owner>/<repo> --skill <name> -a claude-code -g -y
```

## Recherche via antigravity-awesome-skills (1300+ skills)
```bash
# Installer toute la bibliothèque
npx antigravity-awesome-skills --path ~/.claude/skills

# Bundles recommandés par rôle :
# - Web Wizard : frontend-design, api-design-principles, lint-and-validate, create-pr
# - Security Engineer : security-auditor, lint-and-validate, debugging-strategies
# - Essentials : brainstorming, architecture, debugging-strategies, doc-coauthoring, create-pr
```

## Vérifier les skills installés
```bash
npx skills list           # Liste des skills installés
ls ~/.claude/skills/      # Vérification directe
```

## Skills recommandés pour ulk

| Skill | Source | Usage |
|-------|--------|-------|
| `frontend-design` | anthropics/skills | Design UI non-générique (277K+ installs) |
| `react-best-practices` | vercel-labs/agent-skills | Performance React/Next.js (185K+ installs) |
| `create-pr` | antigravity | Workflow PR structuré |
| `security-auditor` | antigravity | Audit sécurité |
| `debugging-strategies` | antigravity | Debug structuré |

## Règle
Avant de créer un skill custom, vérifier si un skill communautaire existe déjà.
`npx skills add <repo> --list` pour explorer.
