---
title: Audit complet ulk v7.0.0
date: 2026-06-24
commit: 72d5318b
mode: blackemperor audit-complet
auditors: [vision-05, ed209-52, hygiene-inline]
---

# Audit complet — ulk v7.0.0

> Généré le 2026-06-24 · commit `72d5318b` · branche `main`
> Orchestré par Black Emperor (18) mode `audit-complet`
> Contexte : post-décommissionnement du site doc Astro (`@ulk/site`)

## Scorecard

| Axe | Score | Source | Note |
|-----|-------|--------|------|
| Qualité code | **7.5/10** | vision (05) | 665 tests verts ; dette = code mort de migrations non soldées |
| Sécurité | **7/10** | ED-209 (52) | 0 blocker exploitable ; durcissement supply-chain à faire (6.2→7.0 vs 06-12) |
| Hygiène repo | **⚠️** | scan inline | 1 🔴 build cassé + résidu décommissionnement |
| CLAUDE.md | **~8/10** | inline | À jour (zéro ref `site/`), v7.0.0 alignée, 77 agents cohérents, 224 lignes |
| Accessibilité | **N/A** | — | Plus de surface web (site décommissionné) |
| Performance | **N/A** | — | perf-auditor archivé ; surface runtime minime (CLI + générateurs) |

**Verdict global** : projet sain et bien testé. **Une régression bloquante** (Dockerfile) introduite par le décommissionnement doit être corrigée. Le reste est de la dette d'amélioration non urgente.

---

## 🔴 CRITICAL — à corriger

### C1 · Dockerfile build un workspace inexistant
- **Fichiers** : `Dockerfile:1-14`, `.dockerignore`
- **Problème** : les 2 stages construisent et servent `@ulk/site` (`RUN npm run build -w @ulk/site` → `COPY /app/site/dist`). Le workspace a été supprimé → `docker build` échoue en dur.
- **Cause** : résidu du décommissionnement site/ (PR #212).
- **Action** : supprimer `Dockerfile` + `.dockerignore` (leur unique objet était de servir le site via nginx). ⚠️ Vérifier d'abord qu'aucun déploiement Coolify/VPS actif ne consomme ce Dockerfile pour servir `ulk.regrets.app`.

---

## 🟠 WARNING

### Hygiène / cohérence
- **H1** · `framework/credits/credits-manual.json:2,138,145,159` — note « regenerate + `site/src/data/credits.json` » obsolète + 3 crédits (Astro, Iconify/astro-icon, Sacred Computer) attribués au site mort → propagés dans `CREDITS.md:177-185,424`. **Action** : retirer ou requalifier ces entrées, régénérer `CREDITS.md`.

### Sécurité (ED-209)
- **S-SEC1** · `framework/tools/cli-registry.json` + `cmd/install_deps.go:135` — A08 supply-chain : recettes `curl|sh` majoritairement non vérifiées (3 SHA256 / ~14) → fallback `sh -c` non vérifié. **Action** : renseigner les champs `*_sha256` pour forcer `verifiedInstall`.
- **S-SEC2** · `internal/installer/bundle.go:123` — CWE-78 : `runInstallCmd` exécute `sh -c installCmd` **sans** l'allowlist `installCmdAllowed()` que `install_deps.go` applique pourtant. **Action** : factoriser le garde-fou dans les deux chemins.

### Qualité code (vision)
- **W1** · `framework/cli/tui/output.go:37-509` — ~24 helpers `Print*` inatteignables (migration `Build*Content` non soldée ; `deadcode` confirme 28 fns mortes). **Action** : passe `deadcode` + suppression + `deadcode` en CI.
- **W2** · `framework/cli/cmd/export.go:119,266,488` — `buildAgentsMD`/`buildGeminiMD`/`groupByCategory` morts derrière les no-op `exportCodex`/`exportGemini` (`_ = registry`). **Action** : supprimer ou recâbler.
- **W3** · `framework/cli/internal/installer/clean.go:37` + `helpers.go:106` — `RemoveOrphans`/`fsRemoveAll` avalent `os.RemoveAll` → `ulk clean` rapporte succès même en cas d'échec. **Action** : propager l'erreur.
- **W4** · `framework/cli/tui/dashboard/server.go:259,263,271` — actions mutatives via `_ = cmd.Run()` ; `/api/action` répond `{"ok":true}` avant exécution. **Action** : remonter les échecs à l'UI.

---

## 🟡 SUGGESTION

### Sécurité (ED-209, durcissement)
- `cmd/.goreleaser.yml` + `.yaml` — CWE-347 : **double config goreleaser** + aucune signature d'artefacts (SHA256 seul). **Action** : supprimer le doublon, ajouter `signs:`/`sboms:` (cosign). *(Recoupé par le scan hygiène : les 2 fichiers pointent vers `ulk.regrets.app`.)*
- `cmd/selfupdate.go:102-104` — CWE-494 : vérif SHA256 « fail-open » (checksum absent = warning, install poursuivie). **Action** : échouer sauf `--allow-unverified`.
- `cmd/selfupdate.go:144-164` — CWE-22 : `extractBinary` sans `filepath.Clean`/garde `..` (mitigé : lecture mémoire). **Action** : durcir si évolution vers écriture disque.
- `cmd/selfupdate.go:125-136` — CWE-367/377 : TOCTOU sur `self+".new"` (nom prévisible). **Action** : `os.CreateTemp` dans le même dir.
- `cheatheet/generate-commands.cjs:93` — CWE-22 : `require()` dynamique depuis `--target`. **Action** : valider `^[a-z0-9-]+$`.

### Qualité code (vision)
- `framework/cli/tui/dashboard/model.go:926-927` — snapshot dupliquée vs `collectSnapshot()`. 
- `gofmt -l` — 4 fichiers non conformes (`cmd/clean.go`, `tui/dashboard/html.go`, `tui/dashboard/model.go`, `tui/launcher.go`) → `gofmt -w` + check pre-commit.
- `scripts/hooks/hardcode-check.sh:22,30` — `local` sous `#!/bin/sh` (SC3043) → passer en bash (cohérence avec `sentinel.sh`).
- `framework/cli/tui/dashboard/html.go:51` — `_ = json.Unmarshal(...)` → statut zéro silencieux ; ajouter flag `StatusOK`.

### Hygiène
- `.claude/hooks-examples/README.md:60`, `.claude/hooks-examples/simplify-ignore.json:4`, `framework/agents/_shared/checklists/README.md:37` — pointeurs d'attribution vers `site/credits.md` (supprimé). **Action** : repointer vers `CREDITS.md`.
- `framework/cli/.goreleaser.*`, `dist/homebrew/Formula/ulk.rb`, `dist/config.yaml` — `homepage: ulk.regrets.app` potentiellement morte. **Action** : confirmer le devenir du domaine, mettre à jour si nécessaire.

---

## ✅ Points forts (à préserver)

- **Tests** : Go 358 ✓ (7 pkgs) · `@ulk/core` 105 ✓ · status-board 17 ✓ · Biome 0 erreur · `go vet` clean.
- **Sécurité** : 0 secret hardcodé, `ANTHROPIC_API_KEY` en header (jamais argv), `ids.json` en `0o600`, clients HTTP avec timeout, dashboard whitelisté + bind `127.0.0.1` + anti-path-traversal. Hooks shell robustes (`refusal-scope.sh`, `sentinel.sh` sanitisent explicitement).
- **Architecture** : `@ulk/core` zéro-dépendance, `installer.go` à l'erreur wrappée systématique, garde-fou collisions d'ID dans `generate-registry.cjs`.
- **Faux positifs écartés** : `CHANGELOG.md` (historique append-only), patterns génériques dans agents (Kirby, scan projet), URLs d'install annotées `// nocheck`.

---

## Rapports détaillés

- Qualité code : `docs/audits/vision-2026-06-24.md`
- Sécurité OWASP : `docs/audits/ed209-2026-06-24.md`

## Prochaines étapes recommandées (priorité décroissante)

1. 🔴 **C1** — Supprimer `Dockerfile` + `.dockerignore` (après check Coolify/VPS).
2. 🟠 **H1** — Nettoyer `credits-manual.json` + régénérer `CREDITS.md`.
3. 🟠 **S-SEC2** — Factoriser l'allowlist dans `bundle.go` (CWE-78).
4. 🟠 **S-SEC1** — Compléter les SHA256 du registre CLI (A08).
5. 🟡 **W1/W2** — Passe `deadcode` + suppression + CI.
6. 🟡 Durcissements self-update (CWE-494/22/367) + signature artefacts goreleaser.
