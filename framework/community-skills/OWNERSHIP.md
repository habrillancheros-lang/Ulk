# Community Skills — Ownership & Maintenance

> Ce fichier définit qui est responsable de mettre à jour chaque famille de skills
> et sous quelles conditions. "La communauté" n'est pas une assignation.

## Règle générale

Chaque famille de skills a un **trigger de mise à jour** et un **responsable désigné**.
Quand le trigger se produit, ouvrir une issue GitHub ulk et assigner le responsable.

---

## Familles

### Figma (7 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/figma/` |
| Source | [figma/figma-developer-mcp](https://github.com/figma/figma-developer-mcp) + Figma Plugin API docs |
| Licence | Figma Terms of Service |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Nouvelle version de l'API Figma · Nouveaux outils MCP `use_figma` · Breaking changes Figma Dev Mode |
| Fréquence estimée | ~2x/an (releases API Figma majeures) |

### Swift/iOS (7 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/swift/` |
| Source | [twostraws/wwdc](https://github.com/twostraws/wwdc) + communauté Apple Developers |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | WWDC (juin) — nouvelles APIs SwiftUI/SwiftData/Concurrency · Swift 6+ · Xcode majeur |
| Fréquence estimée | 1x/an minimum (post-WWDC juin) |

### Flutter (2 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/flutter/` |
| Source | [Harishwarrior/claude-code-skills](https://github.com/Harishwarrior/claude-code-skills) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Flutter 4+ · OWASP Mobile Top 10 révision · Dart 4+ breaking changes |
| Fréquence estimée | ~1x/an |

### Kepano / Obsidian (2 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/kepano/` |
| Source | [kepano/kepano-obsidian](https://github.com/kepano/kepano-obsidian) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Obsidian 2.0+ · API Obsidian plugins breaking changes |
| Fréquence estimée | Rarement (API stable) |

### Nothing Design (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/nothing/` |
| Source | [dominikmartn](https://github.com/dominikmartn) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Mises à jour du Nothing Design System · Nouvelles guidelines brand |
| Fréquence estimée | Rarement |

### Hue — Design Language Generator (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/hue/` |
| Source | [dominikmartn/hue](https://github.com/dominikmartn/hue) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Nouvelle version Hue · Nouvelles phases ou input types |
| Fréquence estimée | Selon releases dominikmartn |

### A11y — RAWeb/RAAM (4 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/a11y/` |
| Source | [RGAA/RAWeb](https://accessibilite.public.lu/fr/raweb1/) · [RAAM 1.1](https://accessibilite.public.lu/fr/raam1/) |
| Licence | Domaine public / Gouvernement luxembourgeois |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Nouvelle version RAWeb · Révision RAAM · WCAG 3.0 final |
| Fréquence estimée | ~1x/2 ans (cycles légaux lents) |

### cwb-app-icon (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/cwb-app-icon/` |
| Source | [Code-with-Beto/skills](https://github.com/Code-with-Beto/skills/tree/main/plugins/cwb-app-icon) — adapté pour Apple natif |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Nouvelle version SnapAI · Nouvel API iOS Liquid Glass · WWDC icon guidelines |
| Fréquence estimée | ~1x/an |

### Architecture Diagram (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/architecture-diagram/` |
| Source | [Cocoon-AI/architecture-diagram-generator](https://github.com/Cocoon-AI/architecture-diagram-generator) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Mises à jour du template HTML/SVG · Nouveaux exemples de diagrammes |
| Fréquence estimée | Rarement (SKILL.md stable, output text-only) |

### Logo Generator (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/logo-generator/` |
| Source | [op7418/logo-generator-skill](https://github.com/op7418/logo-generator-skill) |
| Licence | MIT (déclarée README, pas de fichier LICENSE physique) |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Nouvelle version Gemini API · Nouveaux modèles image Google · Breaking changes google-genai SDK |
| Fréquence estimée | ~1-2x/an · Repo actif (dernière MAJ avril 2026) |

### sync-issues (1 skill, ulk-owned)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/sync-issues/` |
| Moteur | `framework/tools/sync-issues.sh` (0 token, réutilisable hook/cron) |
| Source | ulk (interne) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Changement du schéma frontmatter Faru (`issue:`) · Breaking change `gh` CLI JSON |
| Fréquence estimée | Rarement (contrat stable) · test `framework/tests/sync-issues.test.mjs` |

### Context Audit (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/context-audit/` |
| Source | [Vesely/skills](https://github.com/Vesely/skills) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Changements Claude Code context window · Nouveaux modèles Anthropic |
| Fréquence estimée | ~2x/an |

### Tech Debt Audit (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/tech-debt-audit/` |
| Source | [ksimback/tech-debt-skill](https://github.com/ksimback/tech-debt-skill) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Mise à jour upstream du SKILL.md · Évolutions Claude Code Skills standard · Nouveaux outils stack-specific (knip, ruff, cargo-machete, govulncheck…) |
| Fréquence estimée | ~1-2x/an · Skill simple (un seul SKILL.md), peu de surface de drift |

### Web Design Guidelines (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/web-design-guidelines/` |
| Source | [vercel-labs/agent-skills](https://github.com/vercel-labs/agent-skills/tree/main/skills/web-design-guidelines) · règles fetched depuis [vercel-labs/web-interface-guidelines](https://github.com/vercel-labs/web-interface-guidelines) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Mise à jour upstream du SKILL.md · Évolutions de `command.md` côté `web-interface-guidelines` (rules a11y/focus/copy) |
| Fréquence estimée | ~2-4x/an · Le SKILL.md est mince (~40 lignes) ; la vraie surface évolutive est l'URL `command.md` chargée à chaque run |

### Rogertinch — UX & Game Design (3 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/rogertinch/` (ux-movement-design + laws-of-ux-design + lang-game-design) |
| Source | [rogertinch/claude-skills](https://github.com/rogertinch/claude-skills) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Mise à jour upstream (nouveaux articles UX Movement, révisions Laws of UX, nouvelles publications Eric M. Lang) · Évolutions Claude Code Skills standard |
| Fréquence estimée | ~1-2x/an · Corpus stables (319 articles UX Movement clos, 30 laws figées, 28 tenets Lang) ; surface évolutive minime |

### Dev Workflow Skills — izo (6 skills)
| Champ | Valeur |
|-------|--------|
| Dossiers | `community-skills/oneshot/` · `prompt-creator/` · `merge/` · `skill-manager/` · `environments-manager/` · `agents-managers/` |
| Source | Inbox `docs/_inbox/agents-Melvynx/skills/` — absorbé + amélioré (juin 2026) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Évolutions Claude Code Skills standard · Nouvelles conventions ulk (durability, golden tests) · Releases Better Auth / Codex Local Environments |
| Fréquence estimée | ~1-2x/an · Skills 100% maison — aucune dépendance upstream directe |

### Playwright QA (1 skill)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/playwright-qa/` |
| Source | Inbox `docs/_inbox/Shubam - QA/Prompt.md` — adapté ulk (juin 2026) |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Évolutions API `playwright-cli` · Nouveau format de rapport HTML demandé |
| Fréquence estimée | Rarement — skill workflow, stable par nature |

### Next.js Bundle (4 skills)
| Champ | Valeur |
|-------|--------|
| Dossier | `community-skills/nextjs/` (nextjs-setup-project · nextjs-add-prisma-db · nextjs-setup-better-auth · create-vitejs-app) |
| Source | Inbox `docs/_inbox/agents-Melvynx/skills/` — nettoyé (URLs NowStack supprimées) + amélioré |
| Licence | MIT |
| Responsable | **@izo** (mainteneur ulk) |
| Trigger | Next.js 16+ · Prisma 7+ breaking changes · Better Auth 2.0+ · Tailwind v5 · shadcn/ui breaking changes |
| Fréquence estimée | ~1-2x/an · Évolutions des versions majeures des frameworks |

---

## Process de mise à jour

1. **Détection** : trigger externe (WWDC, release API, etc.) → ouvrir issue `#ULK-XXX [skills] Mettre à jour [famille]`
2. **Audit** : lire le diff source (GitHub compare) et identifier les changements impactants
3. **Mise à jour** : modifier les SKILL.md concernées + incrémenter `source-version:` dans le frontmatter
4. **Test** : invoquer la skill sur un projet réel, vérifier le comportement
5. **Commit** : `chore(skills): update [famille] to [version]`

## Détection de staleness

Chaque SKILL.md contient `source-version:` dans son frontmatter.
Comparer avec la version source actuelle pour détecter une skill obsolète :

```bash
# Futur : tools/check-skills-update.sh (ULK-082)
# Pour l'instant : vérification manuelle via GitHub Releases
```

---

## Décision bundling (ULK-085)

**Contexte** : Les skills Swift (7) sont bundlées par défaut alors qu'elles sont inutiles sur ~80% des projets web. Les skills a11y RAWeb/RAAM (4) sont opt-in. Est-ce cohérent ?

**Décision** : Garder le statu quo, adresser via ULK-081.

| Skills | Bundlé | Justification |
|--------|--------|---------------|
| Figma (7) | ✅ Oui | Usage transversal — web ET mobile |
| Swift (7) | ✅ Oui | **Incohérence reconnue** — devrait être opt-in via `--profile ios` (ULK-081) |
| Flutter (2) | ✅ Oui | **Incohérence reconnue** — devrait être opt-in via `--profile mobile` (ULK-081) |
| context-audit (1) | ✅ Oui | Utile à tous les profils |
| architecture-diagram (1) | ✅ Oui | $0, zero-dep, utile à tous les profils (docs, reverse-doc, spec) |
| A11y RAWeb/RAAM (4) | ❌ Opt-in | Correct — standards géographiquement spécifiques (Luxembourg) · WCAG généraliste couvert autrement |
| Nothing design (1) | ❌ Opt-in | Correct — très niche |
| Obsidian (2) | ❌ Opt-in | Correct — use-case spécifique |
| logo-generator (1) | ❌ Opt-in | Correct — coût API Gemini, clé requise (même modèle que cwb-app-icon) |

**Action** : ULK-081 (`--profile web|ios|mobile|full`) résoudra l'incohérence Swift/Flutter. Les a11y skills restent opt-in — elles sont géographiquement spécifiques et ne doivent pas être imposées.
