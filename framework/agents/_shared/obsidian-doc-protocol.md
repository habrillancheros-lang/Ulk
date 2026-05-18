# Obsidian Doc Protocol — mode legacy spec & todo

> **⚠️ Mode legacy depuis 2026-05-18.** Le mode par défaut ulk est désormais
> `faru` (une spec = un dossier = une carte) — voir `_shared/faru-protocol.md`.
> Ce protocole reste **canonique pour les projets antérieurs au 2026-05-18**
> (qui exposent un `docs/07-spec/spec.md` ou `docs/spec.md` monolithique).
>
> Pour migrer un projet legacy vers faru : `shuri mode=refactor` propose la
> découpe automatique en cartes (voir `faru-protocol.md` § *Migration depuis
> Obsidian*).
>
> Adopté le 2026-04-29 — remplace l'ancien Monoboard Kanban Markdown ad-hoc.
> Référence sources : https://github.com/kepano/obsidian-skills (MIT)

## Principe

La gestion documentaire d'un projet ulk (specs, todo, mémoire) utilise les conventions **Obsidian** comme format pivot :

- chaque fichier est un *vrai* fichier Obsidian (frontmatter + wikilinks + callouts)
- les vues structurées (todo, backlog, dashboard) sont des **Obsidian Bases** (`.base`)
- le board kanban (`docs/todo.md`) est au format du **plugin Kanban Obsidian** (mgmeyers/obsidian-kanban) — un Markdown dont les colonnes sont des `## Heading` et les cartes des `- [ ]` ; lisible à plat hors d'Obsidian
- les diagrammes / flowcharts sont des **JSON Canvas** (`.canvas`)
- accès programmatique via la skill **obsidian-cli** quand Obsidian tourne

Skills associées (bundlées par défaut sous `~/.claude/skills/kepano-*/`) :

| Skill | Usage |
|---|---|
| `obsidian-markdown` | frontmatter · wikilinks · callouts |
| `obsidian-bases` | `.base` (spec, dashboard, vue agrégée du todo) |
| `obsidian-cli` | scripts vault (lecture/écriture/recherche) |
| `json-canvas` | `.canvas` (architecture, mind maps) |
| `defuddle` | extraction Markdown propre depuis le web |

## CLI vault — **obligatoire** : `notesmd-cli` (Yakitrak)

ulk utilise la CLI communautaire **NotesMD CLI** (anciennement *Obsidian CLI*,
renommée pour éviter la confusion avec la CLI officielle bundlée dans l'app
desktop). Source : https://github.com/Yakitrak/notesmd-cli (Go, MIT).

Priorité `required` dans le registre ulk (`framework/tools/cli-registry.json`,
depuis 2026-04-29). Tous les agents qui manipulent spec / todo / mémoire doivent
la considérer comme disponible.

**Pourquoi NotesMD plutôt que la CLI officielle Obsidian ?**
- ne nécessite **pas que l'app Obsidian soit ouverte** → utilisable en CI / headless / hooks Git / cloud routines
- binaire Go statique, autonome, scriptable
- couvre les besoins ulk : open · daily · search · search-content · create · move · delete · list · print · frontmatter · vaults

### Install

| Plateforme | Commande |
|---|---|
| macOS / Linuxbrew | `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli` |
| Windows (Scoop) | `scoop bucket add scoop-yakitrak https://github.com/yakitrak/scoop-yakitrak.git && scoop install notesmd-cli` |
| Arch | `yay -S notesmd-cli-bin` |
| Go | `go install github.com/yakitrak/notesmd-cli@latest` |
| Source | `git clone https://github.com/yakitrak/notesmd-cli && cd notesmd-cli && go build -o notesmd-cli . && sudo install -m 755 notesmd-cli /usr/local/bin/` |

**Vérification** : `notesmd-cli --version`

**Setup vault** (une fois par projet) :

```bash
notesmd-cli add-vault path="$(pwd)"
notesmd-cli set-default-vault name="$(basename "$(pwd)")"
```

### Protocole d'utilisation par les agents

```
si command -v notesmd-cli && notesmd-cli list-vaults >/dev/null 2>&1 :
    → utiliser la CLI (frontmatter atomique, recherche fuzzy, daily natif, met à jour les liens lors d'un move)
sinon :
    → fallback "fichier" : Read/Edit/Write directement sur les .md / .base / .canvas
```

**Note** : la skill kepano `obsidian-cli` (bundle ulk) documente la CLI
**officielle** Obsidian (binaire `obsidian`, exige l'app desktop ouverte).
Elle reste disponible à titre informatif, mais ulk privilégie NotesMD CLI
pour son indépendance vis-à-vis de l'app desktop.

## CLI curl.md — **obligatoire** (URL → Markdown, premier réflexe)

`curl.md` (https://github.com/wevm/curl.md, MIT) est en priorité `required`
dans le registre ulk depuis **2026-05-07**. **Premier réflexe** dès qu'un agent
consulte, cite, extrait ou indexe le contenu textuel d'une URL.

**Remplace** : `WebFetch` et `defuddle parse <url>` (qui devient fallback HTML local).

- **Install** : `curl -fsSL https://curl.md/install.sh | bash` (ou `npm install -g curl.md` · `bun add -g curl.md`)
- **Vérifier** : `curl.md --version`
- **Sans install (1-shot)** : `curl https://curl.md/<URL>` — pratique en CI / hooks

```bash
curl.md https://example.com/article                       # → stdout Markdown
curl.md https://example.com/article > /tmp/article.md     # → fichier
curl.md https://example.com/article \
  | notesmd-cli create name="docs/research/source" content=-
```

**Service public gratuit**, pas d'API key obligatoire. Connexion offerte pour
quotas plus élevés. Voir `_shared/curl-md-protocol.md` pour le détail
(coexistence avec shot-scraper / obscura, fallback, sécurité, plugin Claude).

## CLI Defuddle — **fallback** (HTML local, curl.md down)

`defuddle` (https://github.com/kepano/defuddle, MIT) est passé du rôle
"obligatoire URL→MD" (2026-04-29) au rôle de **fallback** (2026-05-07) — voir
section précédente. Reste `recommended` dans le registre.

À utiliser dans **deux** cas seulement :

1. **Fichier HTML local** : `defuddle parse page.html --markdown`
2. **curl.md indisponible** (réseau coupé, host down, URL privée non réseau-réachable) → fallback explicite avec warning

- **Install** : `npm install -g defuddle` · vérifier `defuddle --version`
- **Note** : le package historique `defuddle-cli` est fusionné dans `defuddle`.

```bash
defuddle parse page.html --markdown                       # fichier local
defuddle parse https://example.com --markdown             # fallback si curl.md HS
defuddle parse page.html --json                           # JSON + metadata
```

### Exemples canoniques (NotesMD CLI)

```bash
notesmd-cli daily                                            # ouvre/crée le daily du jour
notesmd-cli create name="docs/spec/auth" content="# Auth"    # nouvelle note
notesmd-cli print name="docs/spec/auth"                      # lit une note
notesmd-cli search query="auth"                              # fuzzy search par nom
notesmd-cli search-content query="status: in-progress"       # full-text
notesmd-cli frontmatter set name="docs/spec/auth" key=status value=shipped
notesmd-cli move from="docs/spec/old" to="docs/archive/old"  # met à jour les liens
notesmd-cli list folder=docs                                  # arbo du dossier
```

## CLI Pandoc — **invoquée quand requise** (conversion universelle)

`pandoc` (https://pandoc.org, GPL-2.0+) est l'outil canonique pour toute
conversion entre formats de documents. À invoquer dès qu'un agent doit produire
ou consommer un format autre que Markdown / HTML / JSON :

| Source → Cible | Cas d'usage |
|---|---|
| `.docx` ↔ Markdown | livrables client, briefs externes |
| `.pdf` → Markdown | extraction de specs reçues, lectures |
| Markdown → PDF/HTML/EPUB | export de specs, livrables `docs/exports/` |
| Markdown → LaTeX | rapports académiques, thèses |
| `.rst` ↔ Markdown | doc Python/Sphinx |
| `.org` ↔ Markdown | imports Emacs Org-mode |

**Install** : `brew install pandoc` (macOS) · `apt install pandoc` (Debian/Ubuntu) · `winget install pandoc` (Windows).
**Vérification** : `pandoc --version`.

### Règle d'invocation

```
si l'agent doit lire/produire .docx, .pdf, .rst, .org, .epub, .tex, .odt, .html riche :
    → MUST utiliser pandoc (jamais réécrire un parser ad-hoc)
sinon (.md / .base / .canvas / .json natifs) :
    → manipulation directe (skills obsidian-markdown / obsidian-bases / json-canvas)
```

### Exemples canoniques

```bash
pandoc -f docx -t markdown brief-client.docx -o docs/brief.md      # docx → md
pandoc -f markdown -t pdf docs/spec.md -o docs/exports/spec.pdf    # md → pdf
pandoc -f markdown -t html5 -s docs/spec.md -o docs/exports/spec.html
pandoc -f pdf -t markdown spec-recue.pdf -o docs/spec-imported.md  # pdf → md (best effort)
pandoc --from gfm --to commonmark docs/todo.md -o docs/todo-cm.md  # normalisation Markdown
```

### Chaînage type avec curl.md / notesmd-cli

```bash
# Brief Word client → spec Obsidian
pandoc -f docx -t markdown brief.docx \
  | notesmd-cli create name="docs/spec/from-brief" content=-

# Article web → note de recherche Obsidian (curl.md = premier réflexe)
curl.md https://example.com/article \
  | notesmd-cli create name="docs/research/source" content=-

# Spec Obsidian → PDF livrable
pandoc -f markdown -t pdf "$(notesmd-cli print name=docs/spec/auth)" \
  -o docs/exports/spec-auth.pdf
```

## Fichiers canoniques

```
docs/
├── spec.md           — (legacy, conservé) frontmatter + wikilinks
├── spec.base         — (NOUVEAU) Obsidian Base : vue agrégée specs / sous-specs
├── todo.md           — Kanban plugin format (cartes = - [ ])
├── todo.base         — (optionnel) Base de requêtage du todo (par tag, statut, due)
└── _memory/          — vault loop (lovecraft 47)
    ├── decisions/
    ├── patterns/
    └── learnings/
```

## Format `docs/todo.md` — Obsidian Kanban plugin

Le plugin Kanban (mgmeyers/obsidian-kanban) lit un Markdown standard :
- frontmatter `kanban-plugin: board`
- chaque colonne = `## Nom de colonne`
- chaque carte = `- [ ] Texte` (ou `- [x]` pour done)
- les wikilinks `[[...]]` et tags `#xxx` sont rendus

**Squelette obligatoire** :

```markdown
---
kanban-plugin: board
title: Todo — <projet>
tags: [todo, ulk]
---

## Inbox

- [ ] Nouvelle idée à trier #priority/low

## Backlog

- [ ] Implémenter [[Spec — Auth]] #spec/auth

## In progress

- [ ] Refactor router ^card-001

## Done

- [x] Setup CI

%% kanban:settings
{"kanban-plugin":"board","new-note-folder":"docs/_inbox"}
%%
```

**Règles** :
- Colonnes minimales : `Inbox`, `Backlog`, `In progress`, `Done` (les autres sont libres : `Blocked`, `Review`, `Archive`…)
- Une carte = une ligne `- [ ]` ; pour les détails, utiliser un sous-bullet ou un wikilink vers une note dédiée
- Les IDs de carte se font via ancres Obsidian `^card-xxx` (référençables depuis ailleurs)
- Tags obligatoires : `#priority/{low|med|high}`, `#spec/<slug>` quand rattaché à une spec
- Le bloc `%% kanban:settings %%` en fin de fichier est préservé (commentaires Obsidian = `%% ... %%`)

## Format `docs/spec.base` — Obsidian Base

Vue agrégée des specs (et sous-specs si éclatées sous `docs/spec/`) :

```yaml
filters:
  and:
    - file.hasTag("spec")
    - file.inFolder("docs")

formulas:
  status_icon: 'if(status == "shipped", "✅", if(status == "in-progress", "🔄", "📋"))'
  age_days: '(now() - file.ctime).days'

properties:
  formula.status_icon:
    displayName: ""
  status:
    displayName: Status
  owner:
    displayName: Owner

views:
  - type: table
    name: "Specs actives"
    filters:
      and:
        - 'status != "shipped"'
    order:
      - file.name
      - formula.status_icon
      - status
      - owner
      - formula.age_days
    groupBy:
      property: status
      direction: ASC

  - type: cards
    name: "Galerie"
    order:
      - file.name
      - status
      - owner
```

## Format des notes spec (`docs/spec.md` ou `docs/spec/<slug>.md`)

```markdown
---
title: <Titre humain>
date: 2026-04-29
tags: [spec, project/<nom>]
status: in-progress     # draft | in-progress | shipped | archived
owner: <agent-ou-personne>
aliases:
  - <Autre nom>
---

# <Titre>

> [!ABSTRACT]
> Résumé en 2-3 phrases.

## Contexte
...

## Décisions
- [[Decision — Choix archi B]]

## TODO lié
Voir [[todo#Backlog]] (filtre tag `#spec/<slug>`).
```

## Règles inter-agents

1. **Lecture du todo** : toujours parser le format Kanban plugin (colonnes = `## H2`, cartes = `- [ ]`). Ne PAS supposer un format YAML/JSON.
2. **Écriture du todo** : préserver le bloc `%% kanban:settings %%` si présent.
3. **Création d'une spec** : appliquer la skill `obsidian-markdown` (frontmatter + tags + wikilinks). Pour une vue agrégée → `obsidian-bases`.
4. **Diagramme** : `obsidian-bases` ou `json-canvas` selon le besoin (table vs visuel libre).
5. **Hors Obsidian** : tout reste lisible en plain Markdown — frontmatter et wikilinks ne cassent rien dans un éditeur classique.

## Agents impactés (à mettre à jour progressivement)

- **Shuri (01)** — pipeline doc, mode `sync`
- **Task Runner (04)** — lecture/écriture du board kanban
- **Bruce (25)** — orchestration, dashboard
- **2b3 (08)** — checkpoint (mise à jour du todo en fin de session)
- **Lovecraft (47)** — vault loop (déjà aligné)
- **Godspeed (00)** — diagnostic du format `docs/todo.md`

Note : la migration des agents est progressive. Tant qu'un agent n'est pas mis à jour, il continue à écrire l'ancien Monoboard Kanban — qui reste compatible visuellement avec le plugin Kanban Obsidian (même structure `## Colonne` + `- [ ]`). Le seul ajout réellement obligatoire pour activer le plugin est le `kanban-plugin: board` dans le frontmatter.

## Alternative : mode faru (kanban git-natif, un fichier par carte)

**faru** (https://github.com/fluado/faru, MIT) est une alternative à ce protocole
Obsidian pour les projets qui préfèrent le modèle **un dossier = une carte** :

- Chaque spec / tâche / kata est un dossier `docs/backlog/YYYY-MM-DD-TYPE-SLUG/CARD.md`
- Board web live (`faru`, localhost:3000) sans Obsidian
- Auto-commit git atomique par carte
- Dispatch natif vers agents Claude (`faru dispatch <slug>`)
- Dojo scheduler pour les kata récurrents (cron)

Référence complète : `_shared/faru-protocol.md` · CLI registry entry : `faru` (optional).

**Coexistence recommandée dans un même projet** :
- `docs/todo.md` (Obsidian Kanban) → tâches de session (< 1 jour)
- `docs/backlog/` (faru) → specs long-courrier, milestones, kata récurrents

## Migration des projets existants

Pour activer Obsidian Kanban sur un `docs/todo.md` existant :

```bash
# Ajouter le frontmatter en tête (si absent)
{
  echo "---"
  echo "kanban-plugin: board"
  echo "title: Todo — $(basename "$PWD")"
  echo "tags: [todo, ulk]"
  echo "---"
  echo
  cat docs/todo.md
} > docs/todo.md.new && mv docs/todo.md.new docs/todo.md
```

Aucune autre modification n'est requise tant que les colonnes sont des `## H2` et les cartes des `- [ ]`.
