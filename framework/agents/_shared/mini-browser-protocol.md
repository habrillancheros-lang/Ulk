---
name: mini-browser-protocol
type: protocol
description: Protocole partagé `mb` (mini-browser) — CLI primaire pour toute interaction navigateur dans ulk. Session Chrome persistante, observe→act loop, fill/click/key, recording, audit. Remplace shot-scraper/Obscura comme premier réflexe dès qu'un agent doit interagir avec une page (cliquer, remplir, naviguer, enchaîner des étapes).
---

# Mini-Browser Protocol (`mb`)

> Source : https://github.com/runablehq/mini-browser (MIT, runablehq)
> Adopté en base ulk depuis 2026-05-14 (priority `required`, `enabledByDefault: true`).
> CLI Unix : un binaire `mb`, ≈ 20 sous-commandes, chacune lit ses args, écrit sur stdout, compose avec pipes et `&&`.

## Principe

**CLI-first et primaire** : `mb` est le **premier réflexe** dès qu'un agent doit :
- naviguer dans une vraie session Chrome (login → form → multi-étapes)
- observer une page de manière exploitable (`snap` → coords + AX tree → click/fill)
- remplir un formulaire sans connaître son DOM exact (`fill "Email=…" "Password=…"`)
- enregistrer un screencast (`.webm`, `.mp4`, `.gif`)
- faire un audit one-shot (palette + typo + spacing + contraste + a11y + SEO)
- enchaîner des actions sur la même page sans relancer un navigateur à chaque commande

**Coexiste avec** `shot-scraper`, `obscura`, `curl.md` — voir la **table de routage** ci-dessous.

## Installation

```bash
npm install -g @runablehq/mini-browser    # installe mb + mb-start-chrome + mb-restart-chrome
mb --help                                  # vérifier
```

Activé par défaut via `./install.sh` (équivalent `./install.sh --with-mini-browser`).

### Démarrer Chrome (une seule fois par session machine)

`mb` ne lance pas Chrome : il s'y **connecte** via CDP (port 9222). Lancer Chrome manuellement la première fois :

```bash
mb-start-chrome            # no-op si déjà lancé · profil frais 1024×768
mb-restart-chrome          # kill via PID file + relaunch
```

Variables d'environnement honorées (toutes optionnelles) :

| Variable | Défaut |
|---|---|
| `CHROME_PORT` | `9222` |
| `CHROME_BIN` | auto-détecté (`google-chrome-stable`, `chromium`, …) |
| `CHROME_PID_FILE` | `<scripts>/.chrome-pid` |
| `CHROME_USER_DATA_DIR` | `<scripts>/.chrome-profile` |

### Vérification "ready or not"

```bash
which mb && curl -sf http://127.0.0.1:9222/json/version > /dev/null && echo "mb: ready" || echo "mb: setup needed"
```

## Commandes (vue exhaustive)

```
Navigation
  mb go <url>                 navigate (waits networkidle0)
  mb url                      print current URL
  mb back / mb forward        history

Observe
  mb text [selector]          visible text (querySelector, default: body)
  mb shot [file]              screenshot (default ./shot.png) — --width/--height
  mb snap                     interactive elements via AX tree → [i] role "name" (x,y) [state]

Interact
  mb click <x> <y>            --right · --double
  mb type [x y] <text>        with coords: triple-clicks first (selects all)
  mb fill <k=v...>            matches: aria-label > placeholder > name > id > label > #/./[ selector
  mb key <key...>             combos: Meta+a, Ctrl+Shift+T
  mb move <x> <y>             hover
  mb drag <x1> <y1> <x2> <y2>
  mb scroll [dir] [px]        default: down 500

Recording (daemon détaché, state ~/.mb-recorder.json)
  mb record start <file>      .webm | .mp4 | .gif — --fps (30) --scale (1)
  mb record stop              SIGTERM + wait ≤ 60s (encoding)
  mb record status

Tabs (stable target id Chrome)
  mb tab list                 id\turl\ttitle
  mb tab new [url]            print id
  mb tab close [id]           default: last opened — can't close last remaining tab

Utilities
  mb js <code>                eval JS in page — strings raw, objects JSON. `mb js -` reads stdin
  mb wait <ms|selector|networkidle|url:pattern>
  mb audit                    palette + typo + spacing + contrast (CDP) + a11y + SEO (single pass)
  mb logs                     stream console (Ctrl+C to stop)

Flags
  --timeout <ms>   default 30000
  --tab <id>       target tab by stable Chrome target id (default: first page)
  --json           structured output (snap, tab list, logs, audit)
  --right --double
  --width --height          screenshot viewport override
  --fps --scale             recording
```

## Observe → Act loop (pattern agent canonique)

```bash
mb snap                          # list interactive elements + (x, y)
# [0] button "Submit" (512, 380)
# [1] textbox "Email" (512, 245)
mb click 512 380                 # click button at (512, 380)
mb wait networkidle              # let page settle
mb snap                          # observe again, loop
```

`snap` ne renvoie **que les éléments dans le viewport courant** (1024×768 par défaut). Pour aller plus loin : `mb scroll down 500 && mb snap`.

## Fill heuristique (zéro DOM inspection nécessaire)

```bash
mb go "https://example.com/login"
mb fill "Email=user@example.com" "Password=hunter2"
mb key Enter
mb wait url:/dashboard
```

Ordre de matching de `fill` (src/commands/fill.ts:62) :
1. CSS selector si préfixé `#`, `.`, `[`
2. `[aria-label="<key>"]`
3. `[placeholder="<key>"]`
4. `[name="<key>"]`
5. `getElementById("<key>")`
6. `<label>` text contains `<key>` → input `[for]` ou enfant

## Table de routage navigateur

| Use case | Outil primaire | Pourquoi |
|---|---|---|
| **Login → form → multi-étapes** | **`mb`** | Session Chrome persistante, fill heuristique, observe/act |
| **Cliquer / taper / drag / scroll** | **`mb`** | Interaction stateful via CDP |
| **Snapshot interactif (coords)** | **`mb snap`** | AX tree + box model → coords clic directs |
| **Audit page (couleurs/typo/contraste/a11y/SEO)** | **`mb audit`** | Single CDP pass, format texte ou `--json` |
| **Screencast (.webm/.mp4/.gif)** | **`mb record`** | Daemon CDP screencast intégré |
| **Screenshot one-shot URL → fichier** | `mb shot` ou `shot-scraper` | `mb shot` réutilise la session ; `shot-scraper` est stateless et gère `--auth` |
| **PDF d'une URL** | `shot-scraper pdf` | `mb` ne fait pas de PDF |
| **Arbre d'accessibilité d'une URL** | `shot-scraper accessibility` | Snapshot JSON exhaustif ; `mb snap` se limite aux éléments interactifs viewport |
| **Auth interactif → réutiliser un cookie/storage** | `shot-scraper auth` | `mb` n'a pas d'équivalent dédié |
| **Scraping multi-URL parallèle (≥ 5 URLs)** | `obscura scrape` | Workers natifs Rust ~5-10× plus rapides, 30 MB RAM/instance |
| **JS eval sur N URLs stateless** | `obscura fetch --eval` | Plus léger que mb pour du one-shot pur |
| **Serveur CDP pour clients Puppeteer/Playwright** | `obscura serve` | Pas le rôle de mb |
| **URL → Markdown (consultation / extraction texte)** | `curl.md` | Pas de besoin navigateur du tout |

**Règle simple** :
- *Texte d'une URL* → `curl.md`
- *Visuel one-shot, auth, PDF, a11y exhaustif* → `shot-scraper`
- *Scraping parallèle, JS eval massif, CDP* → `obscura`
- *Tout le reste qui touche au navigateur (et tout ce qui est interactif)* → **`mb`**

## JSON output (consommable par jq)

```bash
mb snap --json
# [{"role":"button","name":"Submit","x":512,"y":380,"state":{}}, …]

mb tab list --json
# [{"id":"A1B2…","url":"https://…","title":"…"}, …]

mb audit --json
# {"colors":[…],"families":[…],"contrast":[…],"a11y":{…},"seo":{…}}

mb logs --json
# {"tab":"A1…","type":"error","time":"…","message":"…"}   (JSON lines, streaming)
```

## Multi-tabs (id stable Chrome `targetId`)

```bash
ID=$(mb tab new https://example.com)
mb --tab "$ID" snap
mb --tab "$ID" shot example.png
mb tab close "$ID"
```

L'`id` survit aux ouvertures/fermetures d'autres onglets — utilisable pour orchestrer plusieurs flows en parallèle dans une seule session Chrome.

## Recording (daemon détaché)

```bash
mb record start demo.mp4 --fps 30 --scale 1
# … actions agent …
mb record stop                                 # SIGTERM + attente encodage ≤ 60s
mb record status                               # "Recording to /path/demo.mp4 (12.3s elapsed)"
```

State global dans `~/.mb-recorder.json` (PID, chemin, fps, scale, startedAt). Une seule recording active à la fois. `record status` détecte les états morts et les nettoie automatiquement.

## Audit one-shot

`mb audit` collecte en un passage :
- **palette** : top 12 couleurs (text/bg), fréquence
- **typographie** : familles, tailles (asc), poids
- **spacing** : margins, paddings, border-radius (asc px)
- **contraste** : CDP `Audits.checkContrast` (issues `LowTextContrastIssue` avec ratio + threshold AA)
- **a11y** : images sans alt, inputs sans label, links/buttons sans texte, heading skips, lang, title
- **SEO** : title, meta description, canonical, h1, viewport, og:title/description/image
- **browser issues** : mixed content, CSP, cookies, deprecations (groupés par code)

Mode texte (humain) ou `--json` (structuré). Recouvre partiellement seo-auditor (32), visual-auditor (03), agathe (60) — utile pour un premier passage rapide avant les audits agent spécialisés.

## Overlays (cookie banners / modals)

Les overlays bloquent les clicks. Les retirer en JS avant d'agir :

```bash
mb js 'document.querySelector("[class*=cookie]")?.remove()'
mb js 'document.body.style.overflow="auto"'
```

## Notes & pièges

- **Viewport fixe 1024×768** — `snap` ne voit que l'intérieur. Scroll puis re-snap pour la suite.
- **`go` attend `networkidle0`** — pour les SPAs qui chargent après mount, enchaîner `mb wait ".selector"` ou `mb wait url:/path`.
- **`text` = `querySelector` (premier match)** — préférer `text "main"` ou `text "#content"` à `text "p"`.
- **`type` sans coords** tape au focus courant ; **avec coords** il triple-clique d'abord (sélectionne tout) puis tape.
- **Recording = un seul process à la fois** — `~/.mb-recorder.json` sert de lock. Supprimer le fichier si crash.
- **`tab close` ne peut pas fermer le dernier onglet** — par design (sinon Chrome ferme).
- **JS via stdin** : `cat scrape.js | mb js -` (longs scripts, évite les soucis de quoting).

## Skill amont (alternative à l'install npm)

Une skill `mini-browser` officielle existe côté upstream et reste compatible :

```bash
npx skills add runablehq/mini-browser --all --global
```

ulk privilégie l'install CLI directe (`npm install -g @runablehq/mini-browser` via `--with-mini-browser`) pour ne pas dupliquer la skill — le protocole ci-dessus suffit comme référence agent.

## Règle agents ulk

Tout agent qui :
1. **interagit** avec une page web (click, fill, type, navigate multi-étapes) **doit** utiliser `mb`, pas `shot-scraper javascript` ni `obscura fetch --eval`.
2. **fait un audit one-shot** (couleurs, typo, contraste, a11y, SEO) **devrait** essayer `mb audit` avant de paralléliser les audits agent spécialisés.
3. **enregistre une démo** (screencast) **doit** utiliser `mb record`.
4. **capture un screenshot dans une session déjà ouverte** **doit** utiliser `mb shot` (pas `shot-scraper`).
5. **doit déclarer dans son frontmatter** : `extends: _shared/mini-browser-protocol.md` + ajouter `Bash` aux tools.

Agents concernés (hint d'invocation) : visual-auditor (03), frontend-qa (02), seo-auditor (32), agamotto (17), frodo (62), brique, vision (05), agents qui auditent ou démonstent une UI.

## Liens

- Repo : https://github.com/runablehq/mini-browser
- npm : https://www.npmjs.com/package/@runablehq/mini-browser
- Skill upstream : https://skills.sh/runablehq/mini-browser/mini-browser
- Spec ulk : entrée `mini-browser` dans `framework/tools/cli-registry.json`
