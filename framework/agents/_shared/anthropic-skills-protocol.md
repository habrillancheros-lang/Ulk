# Anthropic Skills Protocol — skills officielles Anthropic disponibles à tous les agents

> Source : `github.com/anthropics/skills` (Apache-2.0 pour la majorité ; `docx`/`pdf`/`pptx`/`xlsx` en *source-available* Anthropic).
> Déclarées en registry dans `framework/skills-sources.json` (préfixe slug `anthropic-`).
> Récupérées et **installées en global** (`~/.claude/skills/`) via `ulk skills update` → **disponibles à tous les agents ulk**.

---

## Principe

Les skills officielles Anthropic sont des compétences de référence, maintenues par Anthropic, couvrant documents bureautiques, design, génération de skills/MCP et test d'apps. Une fois installées en global, **Claude Code les auto-découvre pour n'importe quel agent** (la frontmatter `loads_skills:` d'un agent n'est qu'un *hint* de priorité — elle ne restreint pas l'accès aux skills globales).

Activation (une fois) :

```bash
ulk skills update          # installe toutes les skills registry, dont anthropic-* en global
# ou ponctuellement :
npx skills add anthropics/skills --skill <slug> -a claude-code -g -y
```

---

## Catalogue (17 skills)

| Slug | Rôle | Licence | Hints d'invocation |
|------|------|---------|--------------------|
| `docx` | Création/édition de documents Word (.docx) | Source-available | shuri (01), kami, tony (50) — *complémentaire à `pandoc` (conversion) : docx fait la génération/édition native* |
| `pdf` | Manipulation de PDF (extraction, formulaires, fusion, génération) | Source-available | shuri (01), happy (49) — *complémentaire à `pdftotext`/`pandoc`* |
| `pptx` | Création/édition de présentations PowerPoint | Source-available | obiwan (61), shuri (01) — *complémentaire à `kami` (slides parcheminées)* |
| `xlsx` | Manipulation de classeurs Excel (formules, mise en forme, data) | Source-available | killbill (56), obiwan (61) |
| `algorithmic-art` | Art génératif / algorithmique (p5.js, canvas) | Apache-2.0 | stark (58), logo-generator |
| `brand-guidelines` | Application d'une charte de marque aux livrables | Apache-2.0 | agathe (60), stark (58), marketing-maestro (36) |
| `canvas-design` | Design visuel sur canvas (posters, social, compositions) | Apache-2.0 | stark (58), brigitte (24) |
| `claude-api` | Référence API Claude / SDK Anthropic | Apache-2.0 | happy (49), tony (50) — *doublon partiel avec la skill native `/claude-api` : préférer la native si présente* |
| `doc-coauthoring` | Co-rédaction de documents longs (structure, itération) | Apache-2.0 | shuri (01), strange (16) |
| `frontend-design` | Design frontend / web (HTML+CSS, esthétique) | Apache-2.0 | brique (01-frontend), stark (58), agathe (60) — *coexiste avec `hallmark` (anti-slop) en tête* |
| `internal-comms` | Communications internes (annonces, updates) | Apache-2.0 | brigitte (24), marketing-maestro (36) |
| `mcp-builder` | Génération de serveurs MCP | Apache-2.0 | tony (50), happy (49) |
| `skill-creator` | Création de nouvelles skills (scaffold SKILL.md) | Apache-2.0 | lovecraft (47), tout auteur de skill ulk |
| `slack-gif-creator` | Génération de GIFs pour Slack | Apache-2.0 | brigitte (24) — niche |
| `theme-factory` | Génération de thèmes (couleurs, tokens) | Apache-2.0 | agathe (60), stark (58) — *coexiste avec `/hue`* |
| `web-artifacts-builder` | Construction d'artefacts web self-contained | Apache-2.0 | brique (01-frontend), visual-explainer |
| `webapp-testing` | Test d'applications web (navigateur) | Apache-2.0 | frontend-qa (02), gstack — *coexiste avec `mb`/`shot-scraper`/`obscura`* |

---

## Règles de coexistence

- **Documents** : pour une simple *conversion* de format → `pandoc` (CLI, 0 token). Pour *créer/éditer* un `.docx`/`.pptx`/`.xlsx` natif (formules, styles, tracked changes) → skills `docx`/`pptx`/`xlsx`.
- **PDF** : lecture → `pdftotext "$f" -` (texte brut). Manipulation/génération → skill `pdf`.
- **Design web** : `hallmark` reste **prioritaire** (anti-slop) en tête du `loads_skills` des agents de design ; `frontend-design`/`canvas-design`/`theme-factory` sont des renforts.
- **Test web** : routage navigateur inchangé (`mb` stateful · `shot-scraper` visuel/PDF/a11y · `obscura` parallèle/CDP) ; `webapp-testing` est une skill de méthode complémentaire, pas un remplacement des CLIs `required`.
- **claude-api** : si la skill native `/claude-api` est présente dans la session, la préférer ; sinon `anthropic-claude-api` couvre le même besoin.

---

## Gestion

```bash
ulk skills list                       # liste toutes les sources (dont anthropic-*)
ulk skills update --dry-run           # simule la récupération
```

Mise à jour : pilotée par le daily update-check (Bruce 25, Phase 0.6) qui propose `ulk skills update` quand de nouvelles versions sont disponibles.
