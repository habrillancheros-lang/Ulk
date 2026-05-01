---
kanban-plugin: board
project: ulk Go Installer — Refonte v5
spec: "[[spec-go-installer]]"
agent: tony
created: 2026-05-01
target_version: 5.0.0
estimated: 3-4 sem (solo, senior)
priorities: [P0=critique-MVP, P1=GA, P2=nice-to-have, P3=future]
---

## Backlog

### Phase 0 — Préparation

- [x] 🔴 **[GO-001]** Tag `v4.3.0` (snapshot état actuel) → `git tag -a v4.3.0 -m "snapshot avant refonte Go"` (rollback safety) — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-002]** Lire `docs/spec-go-installer.md` + valider les 3 décisions ouvertes (module path · CLI bundles comportement · app Wails) — P0, XS <!--done:2026-05-01-->
- [x] 🟠 **[GO-003]** Décider du nom du Homebrew tap (`izo/homebrew-tap` vs `ulk-ai/homebrew-tap`) → ouvre la création du repo tap — P0, XS <!--done:2026-05-01-->

### Phase 1 — Refactor module system

- [x] 🔴 **[GO-010]** Créer `internal/module/module.go` — interface `Module` (Key/Flag/Label/Install/Uninstall/Verify/Checksum) + `Registry` typé — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-011]** Créer `assets/` + `go:embed` racines (`agents/`, `skills/`, `community-skills/`, `hooks/`) — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-012]** Migrer `internal/installer/modules.go` (15 modules) → 1 fichier par module sous `internal/module/` (skills group) — P0, M <!--done:2026-05-01-->
- [x] 🟠 **[GO-013]** Refactor `internal/installer/installer.go` — orchestrateur boucle sur `Registry`, plus de switch hardcodé — P0, M <!--done:2026-05-01-->

### Phase 1 — Skills modules manquants (5)

- [x] 🔴 **[GO-020]** Module `hue-skill` — bundle `framework/community-skills/hue/` (dominikmartn, MIT) — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-021]** Module `logo-generator-skill` — bundle + warning si `GEMINI_API_KEY` absent — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-022]** Module `kami-skill` — invocation `npx skills add tw93/kami` (idempotent, log si npm absent) — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-023]** Module `caveman-skill` (compress CLAUDE.md) — bundle `community-skills/caveman/` — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-024]** Module `caveman-output-skill` (output mode -79%) — bundle `community-skills/caveman/caveman-output/` — P0, S <!--done:2026-05-01-->

### Phase 1 — Skills bundlés base manquants au registre (3)

- [x] 🔴 **[GO-025]** Ajouter `symbols` au registry (LSP TS/JS) — base, install par défaut, prereq npm — P0, XS <!--done:2026-05-01-->
- [x] 🔴 **[GO-026]** Ajouter `architecture-diagram` au registry (Cocoon-AI, MIT) — base, $0 — P0, XS <!--done:2026-05-01-->
- [x] 🔴 **[GO-027]** Ajouter `rtk-hook` au registry (PreToolUse base depuis 2026-04-27) — P0, XS <!--done:2026-05-01-->

### Phase 1 — MCP modules (1)

- [x] 🟠 **[GO-030]** Module `stitch-mcp` — config MCP Google design AI (parité `_configure_stitch_mcp` L45-72) — P1, S <!--done:2026-05-01-->

### Phase 1 — Hooks complexes (5 — concentre 60% du risque)

- [x] 🔴 **[GO-040]** Module `accountability` — installer copie `log-accountability.sh` + merge hook JSON — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-041]** Module `context-mode` — installer copie hook script (SQLite runtime = modernc.org/sqlite, décision GO-181) — P0, L <!--done:2026-05-01-->
- [x] 🔴 **[GO-042]** Module `refusal-scope` — installer copie `refusal-scope.sh` hook — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-043]** Module `sentinel` — installer copie `sentinel.sh` (cascade pre-push/pre-deploy) — P0, L <!--done:2026-05-01-->
- [x] 🔴 **[GO-044]** Module `statusline` — installer copie `statusline-command.sh` vers `~/.claude/` — P0, M <!--done:2026-05-01-->

### Phase 1 — Outils & autres (4)

- [x] 🟠 **[GO-050]** Module `faru` — npm install + `.faru` config + `docs/backlog/` bootstrap — P1, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-051]** Module `code-graph` — détection Python 3.10+ + suggestion `pip install code-review-graph` (no-install Go-side, parité du Bash actuel) — P1, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-052]** Module `managed-agents` — porter shell-out `node generate-managed-agents.cjs` en pure Go (parser JSON agents/) — P1, M <!--done:2026-05-01-->
- [x] 🟠 **[GO-053]** Améliorer `agent-teams` — settings.json patch typé (actuel : pas de fichiers à supprimer) — P2, S <!--done:2026-05-01-->

### Phase 1 — CLI bundles (12)

> Tous suivent le même pattern : "registered" dans state.json + détection OS + suggestion `brew install …` (parité Bash, pas d'install brew direct depuis ulk)

- [x] 🟡 **[GO-060]** `cli_bundle.go` — moteur générique (1 module = N CLIs nommés, registered only) — P1, M <!--done:2026-05-01-->
- [x] 🟡 **[GO-061]** Bundle `cloud-clis` (aws · gcloud · doctl · render · railway · netlify · rclone) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-062]** Bundle `database-clis` (mycli · litecli · usql · mongosh · prisma · redis-cli) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-063]** Bundle `security-clis` (sops · age · bw · doppler) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-064]** Bundle `notif-clis` (himalaya · ntfy · slack-cli · terminal-notifier · gcalcli · twilio · pingme) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-065]** Bundle `container-clis` (docker · kubectl · helm · k9s · lazydocker) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-066]** Bundle `monitoring-clis` (vegeta · hyperfine · gping · mtr) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-067]** Bundle `ai-clis` (ollama · apfel · aider · llm) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-068]** Bundle `doc-clis` (mdbook · vale · markdownlint-cli2) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-069]** Bundle `data-clis` (jq · yq · csvkit · duckdb · visidata) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-070]** Bundle `design-clis` (imagemagick · ffmpeg · svgo · sharp-cli) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-071]** Bundle `devops-clis` (terraform · ansible · pulumi · act) — P2, XS <!--done:2026-05-01-->
- [x] 🟡 **[GO-072]** Bundle `mobile-clis` (xcrun · bundler · fastlane · expo · eas-cli) — P2, XS <!--done:2026-05-01-->

### Phase 1 — State machine

- [x] 🔴 **[GO-080]** State.json schemaVersion 2 — `Modules` typé `map[string]ModuleState{Enabled, Version}` — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-081]** Commande `ulk migrate` — v1 → v2, backup automatique avant — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-082]** Champ `BinaryHash` dans state — détection drift binaire embed — P0, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-083]** Champ `History []HistoryEntry` (action, ts, version, duration) — P1, S <!--done:2026-05-01-->

### Phase 2 — Modes & UX

- [x] 🔴 **[GO-100]** Commande `ulk doctor [--fix]` — consolide `verify` + `check` + auto-fix (state corrupted, drift externe) — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-101]** Commande `ulk self-update` — pull dernière release GitHub, replace binaire, conserver state — P0, M <!--done:2026-05-01-->
- [x] 🟠 **[GO-102]** Commande `ulk completion bash|zsh|fish` — cobra builtin, écrire la doc — P1, XS <!--done:2026-05-01-->
- [x] 🔴 **[GO-103]** Flag `--json` partout (`install`, `status`, `verify`, `check`, `doctor`, `update`) — P0, M <!--done:2026-05-01-->
- [ ] 🟠 **[GO-104]** Flag `--impact` sur `install` — diff modules avant/après — P1, S
- [ ] 🟠 **[GO-105]** Mode `ulk install --install-deps [dir]` — porter `cmd_install_deps` (`framework/install/check.sh:52`) — P1, M
- [ ] 🟠 **[GO-110]** TUI wizard multi-step (1: profile → 2: modules → 3: confirm) au lieu de liste plate — P1, M
- [ ] 🟠 **[GO-111]** TUI progress câblée sur `Installer.Run()` (StepMsg via channel) — P1, S
- [ ] 🟡 **[GO-112]** TUI doctor view (interactive fix step-by-step) — P2, M

### Phase 3 — Distribution

- [x] 🔴 **[GO-120]** `.goreleaser.yaml` — builds darwin (amd64+arm64), linux (amd64+arm64), Homebrew formula — P0, M <!--done:2026-05-01-->
- [ ] 🔴 **[GO-121]** Repo Homebrew tap (`izo/homebrew-tap` ou décision GO-003) + GitHub Actions push auto — P0, M
- [x] 🔴 **[GO-122]** Réécrire `install-remote.sh` — détecte OS/arch, télécharge binaire goreleaser, vérifie SHA256, place dans `/usr/local/bin/ulk` (~30 LoC) — P0, S <!--done:2026-05-01-->
- [ ] 🟠 **[GO-123]** Apple notarization (Developer ID + xcrun notarytool) — éviter quarantine sur macOS — P1, M
- [x] 🟠 **[GO-124]** Mettre à jour `README.md` + `site/cli.astro` + `CLAUDE.md` (commandes `brew install …` au lieu de `./install.sh`) — P1, S <!--done:2026-05-01-->

### Phase 4 — Soak & cutover

- [ ] 🔴 **[GO-130]** v5.0.0-rc.1 — release tag, dogfood sur 3 projets internes (ulk, regrets-app, BobVHS) — P0, M
- [x] 🔴 **[GO-131]** `install.sh` réduit à thin wrapper avec deprecation warning explicite (au-delà du `exec ulk install`) — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-132]** Document `MIGRATION.md` v4 → v5 (utilisateurs existants) — P0, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-133]** CHANGELOG entry exhaustive (modules portés, modes nouveaux, breaking changes) — P1, S <!--done:2026-05-01-->

### Phase 5 — Suppression Bash (v5.1, +1 mois)

- [ ] 🟡 **[GO-140]** Supprimer `install.sh` (1116 L) — P3, XS
- [ ] 🟡 **[GO-141]** Supprimer `install-remote.sh` (94 L) — wrapper binaire prend la suite — P3, XS
- [ ] 🟡 **[GO-142]** Supprimer `framework/install/{skills,uninstall,check}.sh` (1449 L) — P3, XS
- [ ] 🟡 **[GO-143]** Supprimer `uninstall.sh` (4 L wrapper) — P3, XS

### Tests

- [x] 🔴 **[GO-150]** Setup `testscript` (rogpeppe/go-internal) — fixtures `testdata/install_*.txt` — P0, M <!--done:2026-05-01-->
- [x] 🔴 **[GO-151]** Test E2E version, status, doctor, check, verify, migrate, completion (12 fixtures .txtar) — P0, S <!--done:2026-05-01-->
- [ ] 🔴 **[GO-152]** Test E2E install interrompu (kill -9) → `doctor --fix` restore — P0, M
- [x] 🔴 **[GO-153]** Test E2E update no-op, check, force (fixtures .txtar) — P0, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-154]** Test E2E --json JSON valide : status/doctor/check/verify — P0, S <!--done:2026-05-01-->
- [ ] 🔴 **[GO-155]** Test E2E uninstall --module=swift-skills — fichiers + state — P0, S
- [ ] 🔴 **[GO-156]** Test E2E uninstall --all — `~/.claude/{commands/ulk,agents/ulk-*,skills/ulk-*}` vide + state.json supprimé — P0, S
- [x] 🔴 **[GO-157]** Test E2E migrate no-state error — P0, M <!--done:2026-05-01-->
- [ ] 🔴 **[GO-158]** Test E2E `verify --strict` détecte fichier modifié hors-ulk — P0, S
- [x] 🔴 **[GO-159]** Test `--json` produit JSON valide partout — P0, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-160]** GitHub Actions matrix `macos-14` (arm64) + `ubuntu-22.04` + `macos-13` (amd64) — P1, M <!--done:2026-05-01-->
- [x] 🟠 **[GO-161]** Coverage report ≥ 85 % sur `internal/module/` (100%) et `internal/installer/` (85.8%) — P1, S <!--done:2026-05-01-->

### Documentation & Communication

- [x] 🟠 **[GO-170]** `framework/cli/README.md` étendu (architecture, conventions module, ajout d'un module) — P1, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-171]** Page `site/install.astro` (Homebrew + curl|sh + go install + clone dev) — P1, S <!--done:2026-05-01-->
- [ ] 🟡 **[GO-172]** Article blog "Migration de 2 663 LoC Bash vers Go" (post-cutover) — P3, M

### Risques identifiés (suivi)

- [x] 🟠 **[GO-180]** Vérifier taille binaire embed final ; si > 50 MB envisager UPX ou hybride community-skills — P1, S <!--done:2026-05-01-->
- [x] 🔴 **[GO-181]** Décider stratégie SQLite : `modernc.org/sqlite` (pure Go) vs `mattn/go-sqlite3` (CGO) — context-mode dépend de ce choix — P0, S <!--done:2026-05-01-->
- [x] 🟠 **[GO-182]** Vérifier coût Apple Developer ID ($99/an) vs alternative `xattr -dr com.apple.quarantine` documentée — P1, XS <!--done:2026-05-01-->

## Todo

(vide — déplacer ici les `GO-001..003` puis `GO-010..013` quand on démarre Phase 1)

## In Progress

(vide)

## Blocked

(vide)

## Done

- [x] **[TONY-001]** Spec rédigée — `docs/spec-go-installer.md` (Tony, 2026-05-01) <!--done:2026-05-01-->
- [x] **[TONY-002]** Todo kanban rédigé — `docs/todo-go-installer.md` (Tony, 2026-05-01) <!--done:2026-05-01-->
