# Étude — Binaire `ulk`, TUI, GUI d'installation, processus de release

> **Date** : 2026-07-03 · **Périmètre** : `framework/cli/` (Go, cobra + Bubble Tea), `scripts/release.sh`, `.goreleaser.yml`, `install.sh`, distribution Homebrew/VPS/self-update.
> **Méthode** : 3 audits parallèles (surface CLI · TUI/UX · release) + étude comparative GUI (Tauri / Wails / Fyne / web locale).
> **Verdict global** : fondation saine (cobra idiomatique, rollback systématique, self-update fail-closed, contrats JSON testés) mais **trois mini-apps TUI aux conventions divergentes**, une **matrice de flags trouée**, un **trou destructif** (`uninstall` sans garde), et une **chaîne de release 100 % locale sans CI** avec signature optionnelle silencieusement sautée.

---

## 0. Résumé exécutif

| Volet | État | Top 3 des problèmes |
|---|---|---|
| **Binaire (surface CLI)** | 🟠 Base saine, cohérence trouée | `uninstall` destructif sans `--dry-run` ni confirmation · usage cobra spammé sur toute erreur runtime (`SilenceUsage` absent) · `export` annonce des fichiers qu'il ne génère pas (drift doc/code) |
| **TUI** | 🟠 Soignée mais incomplète | Onglets du dashboard qui **perdent du contenu hors écran** (AltScreen sans scroll) · curseur réinitialisé toutes les 30 s · launcher **inopérant sous Windows** (`syscall.Exec`) |
| **GUI d'installation** | 🔵 Étude | Recommandation : **web locale servie par le binaire** (phase 1, 0 toolchain), puis **Wails** si vraie app desktop (Go natif). Tauri = viable seulement en mode sidecar JSON, coût Rust élevé. |
| **Release** | 🔴 Risque supply-chain | Bug **self-update Windows** (zip jamais extrait → binaire remplacé par l'archive) · release entièrement sur le poste du mainteneur (CI supprimée 2026-06-04) · cosign/SBOM **silencieusement sautés** si absents, aucune vérification de signature côté client |

Backlog consolidé : **6 P0**, **10 P1**, ~20 P2/P3 — détail en §5.

---

## 1. Audit du binaire — surface CLI

### 1.1 Architecture

- **Framework** : spf13/cobra 1.10.2 (`go.mod:9`) + Bubble Tea 1.3.10 / bubbles 1.0 / lipgloss 1.1. Pas de parsing manuel.
- `ulk` sans argument → launcher TUI 8 entrées puis `syscall.Exec` sur soi-même (`cmd/root.go:19-28`).
- `internal/` : `installer/` (catalog **85 modules**, state.json, rollback, bundles CLI, hooks, MCP), `registry/` (agents, cli_tools, diff checksums), `config/`.
- Points forts : `RunE` + wrap `%w` partout, rollback auto sur `update`, SHA256 fail-closed sur `self-update` et `install-deps`, contrat JSON testé (`json_contract_test.go`, consommé par l'app compagnon macOS).

### 1.2 Écarts de cohérence (extraits — audit complet en annexe A)

**Matrice de flags trouée** :

| Flag | Présent | Absent (le plus dommageable) |
|---|---|---|
| `--json` | status, doctor, check, agents stats | `verify`, `skills list`, `ma list`, `clean`, `install-deps` — pour un toolkit « agent-first / 0 token », c'est le gap n°1 |
| `--dry-run` | install, clean, export, migrate, rollback, skills update, ma provision | **`uninstall`** (destructif !), install-deps, module toggle, self-update |
| `--yes` / confirmation | install-deps uniquement | `uninstall --all` supprime commands/, skills globs et state.json **sans aucune confirmation** (`uninstall.go:49-86`) |
| `--quiet` / `--verbose` | update-check / nulle part | partout ailleurs |

**Autres écarts majeurs** :

- **`SilenceUsage`/`SilenceErrors` jamais définis** → toute erreur runtime (réseau coupé, etc.) imprime l'usage complet + l'erreur. Anti-pattern cobra classique (`root.go:14`).
- **6 commandes de diagnostic** qui se chevauchent : `verify`, `check`, `doctor` (qui prétend les consolider, `doctor.go:17`, sans les avoir absorbés), `update --check`, `update-check`, `self-update --check`.
- **Bilinguisme** : help EN, erreurs FR (`doctor.go:163`, `status.go:132`), questionnaire `init` FR, dashboard EN.
- **`ulk ma` cwd-fragile** : `ids.json` et managed-agents résolus relativement au cwd (`ma.go:259,339,375`) au lieu de `resolveSourceDir` ; exit 0 même si tous les provisionnements échouent (`ma.go:307-336`).
- **Drift doc/code `export`** : codex et gemini sont des **no-ops assumés** (« maintained manually », `export.go:106-130`) alors que CLAUDE.md et le help promettent la génération d'`AGENTS.md`/`GEMINI.md`.
- **Triple mapping manuel** des ~80 flags `--with-*` (`install.go:119-207/412-501/505-597`) alors que le catalog expose déjà `Flag()`/`Key()` — dérives déjà présentes (`--with-swift-skills`, `--with-symbols` au catalog mais sans flag ; `--with-spi-mcp` documenté dans install-reference.md mais **inexistant**).
- **`make build` n'injecte pas la version** (`Makefile:6-7`) → binaire dev = « dev » → `self-update` propose toujours une « mise à jour ».
- Divers : `check --json` perd `--impact` et les skills (`status.go:205-214`) · `module toggle` caché alors que c'est la meilleure API scriptable · rapports éparpillés (`.ulk-reports/` cwd vs `~/.ulk-reports/`) · completions cobra jamais installées/documentées · pas de man pages · exit codes non différenciés (1 pour tout).

---

## 2. Audit TUI — gaps UI/UX

### 2.1 Inventaire

Cinq programmes Bubble Tea : **wizard** install 4 étapes (`tui/wizard.go`, 862 l., inline), **launcher** (`tui/launcher.go`, AltScreen), **progress** d'install (`tui/progress.go` + `fast.go`), **panel** viewport générique (`tui/panel.go` — seul écran avec souris), **dashboard** 6 onglets (`tui/dashboard/model.go`, 1 196 l., AltScreen, filtres, actions, auto-refresh 30 s, export HTML + serveur SSE).
8 commandes restent en `fmt.Print` brut sans palette ni glyphes (`agents`, `export`, `install-deps`, `ma`, `selfupdate`, `uninstall`, `module`, `migrate`) — rupture visuelle nette.

### 2.2 Bugs UX (P0)

1. **Contenu perdu hors écran** : les onglets Modules/CLIs/Skills du dashboard n'ont **aucun scroll** — en AltScreen, tout ce qui dépasse la hauteur du terminal est invisible et inaccessible (seul `renderAgents` pagine, `model.go:822-837`). Sur un terminal standard avec ~60 modules, la moitié de l'onglet n'existe pas.
2. **Curseur réinitialisé toutes les 30 s** : l'auto-refresh (`snapshotMsg`) force `m.cursor = 0` (`model.go:242`) — l'utilisateur qui navigue dans 77 agents est ramené en haut de liste en pleine lecture.
3. **Ctrl+C n'annule pas l'installation** : `tea.Quit` (`progress.go:208-210`) mais la goroutine d'install continue (`fast.go:48-60`) — install fantôme + data race sur `runErr`.
4. **Launcher décoratif sous Windows** : `syscall.Exec` (`cmd/root.go:28`) n'existe pas sous Windows → toute sélection échoue ; `sh -c` pour installer un CLI (`dashboard/model.go:338`) et recettes brew proposées sous Windows (`model.go:973-996`).
5. **Hint obsolète** : le splash affiche `-y installation rapide` (`screens.go:57-58`) alors que le flag est `--fast` — `ulk install -y` = erreur cobra.
6. **Détection TTY en 3 versions** : panel teste stdout ✅, launcher teste stdin, **wizard et progress ne testent rien** — en CI, `ulk install` pollue les logs d'ANSI avant de retomber accidentellement sur les défauts ; `ulk dashboard | cat` lance l'AltScreen dans le pipe (`cmd/dashboard.go:63`).

### 2.3 Design system absent

- **Zéro `lipgloss.AdaptiveColor`** dans tout le paquet : deux palettes hex sombres codées en dur — « ulk Design System » (`wizard.go:14-28`, où `cMauve` est… un bleu) vs Catppuccin Mocha (`dashboard/model.go:19-34`), **mêmes noms de variables, couleurs différentes**. Illisible sur terminal clair. Troisième copie dans le CSS HTML (dark-only, `html.go:125-139`), quatrième dans `docs/design.md`.
- ~120 `lipgloss.NewStyle()` éparpillés sans registre commun ; glyphes Unicode (`▸ ● ◐ ✓ ✗ █`) sans fallback ASCII ; diviseurs `Repeat("─", 54)` codés en dur (cassent < 56 colonnes, ne s'étirent pas) ; couleur ANSI brute `Color("196")` (`status.go:73`).
- **Sous-utilisation de `bubbles`** (pourtant en go.mod) : textinput, list, table, help/key réinventés à la main — trois implémentations de barre d'aide, tri à bulles O(n²) (`model.go:1181`), troncature par octets qui coupe l'UTF-8 (`model.go:860,1012`) alors que `truncateRunes` existe (`detail.go:17`).
- Mélange FR (wizard/launcher) / EN (dashboard) au sein du même binaire.

### 2.4 États & robustesse

- `loadSnapshot` **avale les erreurs** (`model.go:928`) → un `ulk` cassé donne un dashboard tout à zéro plutôt qu'une erreur (`StatusOK` existe mais n'est jamais rendu).
- Checks GitHub **sans timeout** (`updates.go:125-146`) ; `probeCLIs` : 14 exec séquentiels re-lancés toutes les 30 s (`model.go:992-1019`).
- Le dashboard `d` supprime une skill via `os.RemoveAll` direct, sans backup ni passage par `ulk` (`model.go:889-895`) — contraire à la philosophie rollback du CLI.
- Confirmation du wizard : compteurs par section seulement, on valide à l'aveugle après un drill-down (`wizard.go:800-833`).

---

## 3. Étude — GUI d'installation

### 3.1 Contexte et exigences

Le wizard TUI actuel est le seul front d'installation. Une GUI viserait : le public non-terminal, une meilleure découvrabilité des ~85 modules/flags, et un install guidé multi-étapes avec retour visuel. Atouts existants à réutiliser : **moteur d'install en Go** (`internal/installer`), **contrat JSON testé** (`ulk status --json`, déjà consommé par une app compagnon macOS), et **un serveur HTTP local + export HTML déjà écrits** (`tui/dashboard/server.go`, 395 l. ; `html.go`).

### 3.2 Comparatif

| Option | Langage | Poids app | Toolchain | Intégration avec `internal/installer` | Maturité (07/2026) | Risques |
|---|---|---|---|---|---|---|
| **A. Web locale servie par `ulk`** (`ulk install --gui` → ouvre `http://127.0.0.1:PORT`) | Go (existant) | **0 Mo** (binaire actuel) | **Aucune nouvelle** | **In-process** — import direct du moteur | Infra déjà écrite (server.go, SSE, html.go) | UX « page navigateur » (pas d'icône dock) ; sécuriser le port local (token, déjà amorcé `server.go:104-141`) |
| **B. Wails v2** (webview native + backend Go) | Go | ~8–15 Mo | Go + WebView2/WebKit | **Import direct** du moteur Go — zéro IPC | v2 **stable** (2.12) ; v3 encore **alpha.96** (mai 2026) — ne pas partir sur v3 | WebKitGTK requis sous Linux ; v3 alpha = attendre |
| **C. Tauri v2** (Rust + webview native) | **Rust** (nouveau) | ~0,6–3 Mo core | Rust + Node + WebView | **Sidecar obligatoire** : embarquer `ulk` et le piloter via le contrat `--json` (aucun import possible du Go) | v2 **stable**, écosystème le plus actif | Nouvelle toolchain Rust dans un monorepo Go/Node ; duplication de logique si le contrat JSON est incomplet (cf. §1.2 : `verify`, `skills list` sans `--json`) |
| **D. Fyne** (GUI pure Go, canvas) | Go | ~20 Mo | Go seul | Import direct | Stable | Look non natif, accessibilité faible, pas de HTML/CSS → design system Arcana à réimplémenter en canvas |
| **E. Electron** | Node | 80–150 Mo | Node | Sidecar | Stable | Poids/RAM disqualifiants pour un installeur |

Repères chiffrés : Tauri ~0,6 Mo core / installeurs 3–15 Mo ; Wails ~8 Mo (Windows x64) ; Fyne ~20 Mo ; Wails v3 toujours alpha (v3.0.0-alpha.96, 25 mai 2026).

### 3.3 Recommandation

**Phase 1 (quasi-gratuite, recommandée) — Option A** : `ulk install --gui` sert un installeur web local en réutilisant `dashboard/server.go` (serveur 127.0.0.1 + SSE déjà là) et le moteur d'install in-process. Le wizard 4 étapes se transpose en pages HTML (profil → sections → modules → confirmation → progress SSE). C'est aussi le chemin qui force à combler les vrais gaps (états d'erreur, i18n, contrat JSON complet) au bénéfice du TUI et de l'app macOS.

**Phase 2 (si vraie app desktop souhaitée) — Option B (Wails v2)** : même langage, import direct de `internal/installer`, la web-UI de la phase 1 se réutilise telle quelle comme frontend Wails. Basculer sur Wails v3 quand il sortira de l'alpha.

**Tauri** : à retenir **uniquement** si l'équipe veut investir Rust et assume le pattern sidecar : `ulk` embarqué comme binaire externe, piloté par `--json`/SSE. Prérequis dans tous les cas : compléter la matrice `--json` (§1.2) — c'est le vrai socle de *n'importe quelle* GUI, y compris l'app macOS existante. Le site vitrine étant en Astro, les compétences web sont déjà dans la place ; c'est la toolchain Rust qui est le coût marginal, pas le frontend.

**Anti-recommandations** : Fyne (design system Arcana impossible à porter proprement, a11y), Electron (poids), Wails v3 (alpha).

---

## 4. Audit du processus de release

### 4.1 Flux actuel

```
Poste du mainteneur (AUCUNE CI — supprimée 2026-06-04, cf. scripts/hooks/pre-push:2)
│
├─ make release VERSION=vX.Y.Z → scripts/release.sh
│   ├─ validations : semver, branche main, worktree propre, drift package.json/README (release.sh:42-95)
│   ├─ go test ./... UNIQUEMENT (ni node --test, ni vitest, ni Biome) (release.sh:166-169)
│   ├─ git tag (non signé) poussé AVANT le build (release.sh:175-180)
│   ├─ goreleaser release --clean [--skip=sign,sbom si cosign/syft absents] (release.sh:189-194)
│   │    ├─ 6 binaires darwin/linux/windows × amd64/arm64
│   │    ├─ checksums.txt · cosign keyless · SBOM syft (.goreleaser.yml:29-48)
│   │    ├─ GitHub Release izo/Ulk + formule Homebrew → izo/homebrew-tap
│   │    └─ URLs brew = https://releases.regrets.app/… (VPS perso, .goreleaser.yml:61)
│   └─ upload VPS APRÈS la publication (rsync tar.gz/zip/checksums — PAS les .sig/.pem/SBOM)
│
Consommation : brew (VPS) · git clone + install.sh (build local) · ulk self-update (GitHub + SHA256)
```

**À préserver** : self-update fail-closed (SHA256 obligatoire, staging atomique anti-TOCTOU, garde path-traversal, `selfupdate.go:129-203`) · garde anti-drift version · rollback auto de `ulk update` · update-check quotidien propose-only 0 token.

### 4.2 Risques

**🔴 Critiques**

| # | Risque | Preuve |
|---|---|---|
| C1 | **Bug Windows self-update : le `.zip` n'est jamais extrait** — `extractBinary` ne gère que `.tar.gz` → `ulk.exe` remplacé par l'archive brute, avec checksum « vérifié » (faux sentiment de sécurité) | `selfupdate.go:113-119` vs `.goreleaser.yml:24-26` |
| C2 | **Release 100 % locale** : build, tag, formule brew et VPS depuis le laptop. Poste compromis = chaîne compromise ; checksums et signature produits par la même machine que les artefacts → ne protègent de rien. Aucune provenance SLSA. | `release.sh` entier |
| C3 | **Signature + SBOM silencieusement sautés** si cosign/syft absents (`--skip=sign,sbom`) et **aucune vérification de signature côté client** — le SHA256 vient du même GitHub Release que le binaire (même domaine de confiance). | `release.sh:189-193`, `selfupdate.go:84-106` |
| C4 | **Homebrew dépend d'un VPS perso** (SPOF) avec **ordre incorrect** : formule poussée avant l'upload VPS → fenêtre 404 ; si `ssh vps` échoue, URLs brew mortes sans rollback ; `.sig`/`.pem`/SBOM jamais rsyncés. | `.goreleaser.yml:61`, `release.sh:196-224` |

**🟠 Importants** : tag poussé avant le build (orphelin si goreleaser échoue) et non signé · tests de release incomplets (Go seul) · builds non reproductibles (pas de `-trimpath`, `mod_timestamp`, `CGO_ENABLED=0`) · deux canaux divergents (brew→VPS vs self-update→GitHub ; `install.sh:17-18` re-signe une cible différente de celle remplacée par self-update) · **changelog non gaté et incohérent** (`framework/cli/CHANGELOG.md` : pas d'entrée v7.2.0, `## Unreleased` sous v7.1.0) · version locale trompeuse (`git describe --abbrev=0` → un build à +50 commits s'annonce comme le tag ; clone sans tags → « dev ») · docs périmées (`MIGRATION.md` décrit un release.yml fantôme et le mauvais tap ; `homebrew/ulk.rb.template` = code mort, « 80 agents », homepage divergente).

**🟡 Mineurs** : update-check.sh greppe des chaînes localisées FR/EN (fragile) · API GitHub non authentifiée (rate-limit 60/h) · `install.sh` exige la toolchain Go sans message dédié ni fallback binaire · casse `izo/ulk` vs `izo/Ulk`.

---

## 5. Backlog consolidé priorisé

### P0 — Corriger immédiatement

| # | Action | Volet | Réf |
|---|---|---|---|
| 1 | **Fix self-update Windows** : chemin `archive/zip` dans `extractBinary` + test | Release | `selfupdate.go:113-119` |
| 2 | **`uninstall` : `--dry-run` + confirmation/`--yes`** (seule op destructive sans garde) | CLI | `uninstall.go:27-86` |
| 3 | **Scroll généralisé du dashboard** (viewport ou pagination sur Modules/CLIs/Skills) + préserver le curseur sur auto-refresh | TUI | `dashboard/model.go:242,657-798` |
| 4 | **Rendre cosign/syft obligatoires** en release non-dry (échouer au lieu de skip) + réordonner upload VPS avant publication (ou brew → assets GitHub) | Release | `release.sh:189-224` |
| 5 | **Ctrl+C annule l'install** (context.Context) + détection TTY unifiée `tui.IsInteractive()` appliquée à wizard/progress/launcher/dashboard | TUI | `fast.go:43-66`, `panel.go:121` |
| 6 | **Windows** : launcher `exec.Command` au lieu de `syscall.Exec` ; `sh -c` → `cmd /c` conditionnel | TUI/CLI | `root.go:28`, `dashboard/model.go:338` |

### P1 — Cohérence & chaîne de confiance (semaines)

| # | Action | Volet |
|---|---|---|
| 7 | **Réintroduire une CI minimale** : `test.yml` (go + node + vitest + biome) et `release.yml` tag-triggered avec goreleaser + cosign keyless OIDC (identité workflow) + attestation SLSA ; `release.sh` conservé comme fallback documenté | Release |
| 8 | **Vérification cosign côté client** dans `self-update` (identité épinglée) — sinon le SHA256 ne protège que de la corruption réseau | Release |
| 9 | **`--json` partout** (`verify`, `skills list`, `ma list`, `clean`, `install-deps`) + compléter `check --json` — socle de toute GUI future et de l'app macOS | CLI |
| 10 | **`tui/theme` partagé** : palette unique en `AdaptiveColor` (clair/sombre), fusion des 2 palettes contradictoires, glyphes centralisés avec fallback ASCII, diviseurs dérivés de la largeur | TUI |
| 11 | **`SilenceUsage: true`** + exit codes différenciés (1=échec, 2=usage, 3=findings doctor/verify) | CLI |
| 12 | **Fusionner la surface de diagnostic** : doctor absorbe verify/check (alias dépréciés) ; clarifier `update --check` vs `update-check` | CLI |
| 13 | **Générer les flags `--with-*` depuis le catalog** (supprime le triple mapping, expose swift-skills/symbols, tue `--with-spi-mcp` fantôme) | CLI |
| 14 | **Réparer le drift `export`** (générer AGENTS.md/GEMINI.md ou corriger doc + help) | CLI |
| 15 | Builds reproductibles (`-trimpath`, `CGO_ENABLED=0`, `mod_timestamp`) + tags signés + suite de tests complète dans release.sh | Release |
| 16 | Gater le changelog dans la garde de drift + réparer `framework/cli/CHANGELOG.md` (v7.2.0, Unreleased en tête) | Release |

### P2 — UX fonctionnelle & unification (mois)

- **GUI phase 1** : `ulk install --gui` (web locale sur l'infra `dashboard/server.go`) — cf. §3.3 ; réévaluer Wails v2/v3 ensuite.
- Unifier les canaux de distribution (brew + self-update sur GitHub Releases, VPS = miroir) ; version embarquée honnête (`git describe --dirty --always` + commit hash, y compris `make build`).
- Composant help partagé (`bubbles/help` + `key`), filtre `/` sur Modules et le drill-down wizard, souris/molette, confirmation wizard avec liste des modules, timeout HTTP + `StatusOK` rendu, `probeCLIs` parallèle, recettes d'install unifiées sur `cli-registry.json`.
- Une seule langue (ou i18n pilotée par `LANG`) sur CLI + TUI + HTML ; mode clair du rapport HTML (`prefers-color-scheme`).
- `ulk ma` via `resolveSourceDir` + erreur si 0 provisionné ; `skills remove` avec backup au lieu de `os.RemoveAll` ; completions installées par install.sh + formule brew ; man pages `cobra/doc` ; emplacement unique des rapports ; dé-cacher `module toggle`.
- Durcir update-check.sh (sortie `--json` côté ulk au lieu de grep localisé) ; publier checksums + doc de vérification sur releases.regrets.app ; nettoyer MIGRATION.md et supprimer `homebrew/ulk.rb.template` (code mort).

### P3 — Dette

- Adopter `bubbles/textinput`/`table`/`list` ; supprimer tri à bulles, `styleStat.Copy()` déprécié, code mort (`--wizard`, `printProgress`, `wrapToLines`, branche `_accountability_used`, couleurs inutilisées) ; troncatures runes-safe partagées ; `io.Writer` injectable dans `screens.go`/`output.go` ; factoriser les 3 splashes et les 2 recaps ; `os.Getenv("HOME")` → `os.UserHomeDir()` ; `io.Copy` dans export.

---

## Annexe A — Rapports détaillés

Les trois audits sources (surface CLI, TUI/UX, release) contiennent l'intégralité des findings avec références `fichier:ligne` ; ce document en est la synthèse consolidée. Chiffres clés :

- **CLI** : 22 commandes (+ completion/help cobra non documentées), 85 modules au catalog, ~80 flags `--with-*` mappés à la main en 3 endroits.
- **TUI** : ~6 600 lignes, 5 programmes Bubble Tea, ~120 styles lipgloss éparpillés, 2 palettes contradictoires, 0 `AdaptiveColor`.
- **Release** : 6 binaires (3 OS × 2 arch), 0 workflow CI, signature/SBOM configurés mais optionnels, 2 canaux de distribution divergents.

## Annexe B — Sources externes (étude GUI)

- Wails v3 : statut alpha (v3.0.0-alpha.96, 2026-05-25) — [wails.io/changelog](https://wails.io/changelog/) · [v3.wails.io](https://v3.wails.io/) · [issue #5052](https://github.com/wailsapp/wails/issues/5052)
- Comparatifs poids/RAM : [Tauri vs Electron vs Wails 2026](https://www.digitalapplied.com/blog/desktop-apps-web-stack-tauri-electron-deno-wails-2026) · [Wails vs Tauri micro-benchmark](https://muthuishere.medium.com/%EF%B8%8F-micro-benchmarking-desktop-frameworks-wails-go-vs-tauri-rust-599296bed2e2) · [tauri discussion #3521](https://github.com/tauri-apps/tauri/discussions/3521) · [web-to-desktop-framework-comparison](https://github.com/Elanis/web-to-desktop-framework-comparison)
