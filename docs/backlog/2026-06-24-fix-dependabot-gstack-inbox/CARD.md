---
title: Corriger les 7 alertes Dependabot dans docs/_inbox/ (gstack vendoré)
type: fix
status: done
assigned: ed209
created: 2026-06-24
edited: 2026-06-24
description: 7 alertes Dependabot ouvertes (6 medium, 1 low) — toutes dans docs/_inbox/agents-Melvynx/skills/gstack/ (copie vendorée de gstack v1.58.1.0 pour évaluation). Dépendances npm vulnérables : mermaid <11.15.0 (XSS/injection CSS/DoS), @excalidraw/* <0.18.1 (XSS KaTeX), diff <8.0.3 (DoS parsePatch).
priority: P3
effort: S
tags: [security, dependabot, npm, gstack, inbox, mermaid, excalidraw]
---

# Corriger les alertes Dependabot — gstack vendoré dans _inbox/

## Contexte

Repéré en post-merge du batch Black Emperor (2026-06-24, commit 3f6f0d87). Toutes les alertes sont isolées dans `docs/ _inbox/agents-Melvynx/skills/gstack/` — une copie complète du repo garrytan/gstack (v1.58.1.0) importée pour évaluation. Elles n'affectent **pas** le codebase principal (`framework/`, `framework/cli/`).

### Alertes ouvertes (#35–#45 → 7 ouvertes)

| # | Package | Sévérité | Fix | CWE / Impact |
|---|---------|----------|-----|--------------|
| 44 | `mermaid` | medium | ≥11.15.0 | CSS injection (config) |
| 43 | `mermaid` | medium | ≥11.15.0 | DoS Infinite Loop (Gantt) |
| 42 | `mermaid` | medium | ≥11.15.0 | HTML injection (classDef state) |
| 41 | `mermaid` | medium | ≥11.15.0 | CSS injection (classDefs) |
| 40 | `@excalidraw/mermaid-to-excalidraw` | medium | ≥1.1.3 | XSS KaTeX |
| 39 | `@excalidraw/excalidraw` | medium | ≥0.18.1 | XSS KaTeX |
| 45 | `diff` | low | ≥8.0.3 | DoS parsePatch/applyPatch |

Manifest : `docs/ _inbox/agents-Melvynx/skills/gstack/lib/diagram-render/package.json` (6 alertes) + `docs/ _inbox/agents-Melvynx/skills/gstack/package.json` (1 alerte).

## Options de résolution

### Option A — Supprimer le vendoring (recommandée)

`docs/_inbox/` est une zone de staging pour évaluation. Si gstack est disponible via `ulk skills update` (npx/registry), la copie locale n'a plus de raison d'être.

```bash
git rm -r "docs/ _inbox/agents-Melvynx/skills/gstack"
# ou tout _inbox si le contenu est épuisé
```

→ Ferme les 7 alertes, supprime la dette de maintenance future.

### Option B — Mettre à jour les dépendances vendorées

```bash
cd "docs/ _inbox/agents-Melvynx/skills/gstack"
npm update mermaid @excalidraw/excalidraw @excalidraw/mermaid-to-excalidraw diff
npm update --prefix lib/diagram-render mermaid @excalidraw/excalidraw @excalidraw/mermaid-to-excalidraw
```

→ Conserve le vendoring, ferme les alertes, mais crée un overhead de maintenance.

### Option C — Exclure _inbox/ du scan Dependabot

Ajouter dans `.github/dependabot.yml` :
```yaml
# (ajout à la config existante ou création)
# Exclure les répertoires de staging non-prod
```

→ Silence les alertes sans corriger les vulnérabilités. À utiliser uniquement si `_inbox/` est purement inerte (aucun code exécuté).

## Tâches

- [x] Vérifier si `docs/_inbox/agents-Melvynx/` est encore utile ou si l'évaluation gstack est terminée
- [x] Appliquer l'option A : `git rm -r "docs/ _inbox/agents-Melvynx/skills/gstack"` (1083 fichiers, gstack v1.58.1.0)
- [x] Alertes Dependabot #39–#45 fermées (dismissed: tolerable_risk — surface supprimée)

## Definition of Done

- 0 alertes Dependabot ouvertes sur le repo
- Aucune régression sur `ulk skills list` (gstack doit rester accessible si utilisé)
