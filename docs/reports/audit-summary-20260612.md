# Audit complet ulk — 2026-06-12

> Orchestré par Black Emperor (mode `audit-complet`)
> Périmètre : CLI Go + packages TS + roster d'agents + site Astro
> Commit : `322a252` · Branche : `main`

## Scores

| Axe | Score | Auditeur | Rapport détaillé |
|-----|-------|----------|------------------|
| 🔒 Sécurité | **6.2/10** | ed209 | `docs/audits/ed209-20260612.md` |
| ⚡ Perf (site) | **6.8/10** | perf-auditor | `docs/audits/site-perf-a11y-20260612.md` |
| ♿ A11y (site) | **7.2/10** | a11y-auditor | `docs/audits/site-perf-a11y-20260612.md` |
| 🤖 Roster agents | **7.5/10** | roster-health | `docs/audits/roster-20260612.md` |
| 🧱 Code (Go+TS) | **7.6/10** | code-auditor | `docs/audits/code-20260612.md` |

**Score global pondéré (Sécurité > Perf > Qualité > Style) : ~7.0/10**

Aucun blocker `CRITICAL` sécurité OWASP, mais **3 findings HIGH** sur la chaîne d'approvisionnement et l'exécution de commandes. Le code exécutable est sain (7.6) ; les principaux risques sont des **patterns supply-chain** (curl|bash sans checksum, `sh -c` sur JSON) et des **références à des agents archivés** dans des instructions actives.

## Blockers & findings prioritaires (consolidés)

### 🔴 Priorité 1 — Sécurité supply-chain (HIGH)

| ID | Finding | Fichier:ligne | Remédiation |
|----|---------|---------------|-------------|
| SEC-1 | `sh -c installCmd` sur JSON non validé → exec arbitraire | `framework/cli/cmd/install_deps.go:103` | Whitelist de préfixes + args séparés (pas de `sh -c`) |
| SEC-2 | 14 `curl\|bash` sans checksum (rtk, curl.md, fly, docker, helm, pulumi, ollama…) ; 2 branches HEAD flottantes | `framework/tools/cli-registry.json` | Aligner sur le modèle `selfupdate.go` (SHA256 via checksums.txt) |
| SEC-3 | Prompt injection vault → skill persistante chargée par tous les agents | `framework/tools/auto-skill-generate.sh:92-151` | Sanitiser le contenu inséré + forcer `--pending` (pas d'auto-promotion) |

### 🔴 Priorité 2 — Bugs code exécutable (CRITICAL)

| ID | Finding | Fichier:ligne | Remédiation |
|----|---------|---------------|-------------|
| COD-1 | HTTP sans timeout → `ulk ma` / `ulk self-update` bloquent indéfiniment | `cmd/ma.go:236,430` · `cmd/selfupdate.go:220` | `http.Client{Timeout: …}` au lieu de `http.DefaultClient` |
| COD-2 | Parser YAML maison tronque silencieusement les system prompts → managed agents provisionnés avec prompt vide | `cmd/ma.go:84` | Remplacer par `gopkg.in/yaml.v3` |
| COD-3 | `await import()` top-level + chemin relatif codé en dur | `status-board/src/collector.js:15` | Import statique / résolution robuste du chemin monorepo |

### 🔴 Priorité 3 — Roster : références à agents archivés (CRITICAL)

| ID | Finding | Fichier:ligne | Remédiation |
|----|---------|---------------|-------------|
| ROS-1 | `visual-auditor` invoque `perf-auditor` (archivé) | `framework/agents/frontend/03-visual-auditor.md:502` | Re-pointer vers l'agent actif équivalent ou retirer l'invocation |
| ROS-2 | `shuri` invoque `obsidian-vault (39)` (archivé) | `framework/agents/docs/01-shuri.md:1137` | Idem |
| ROS-3 | 11 références à 16 agents archivés dans des corps actifs | (seo-auditor, backoffice-auditor, cutkiller, claude-md-optimizer, skills-radar…) | Sweep + correction |

### 🟠 Priorité 4 — Site (quick wins fort ratio impact/effort)

| ID | Finding | Fichier:ligne | Remédiation |
|----|---------|---------------|-------------|
| WEB-1 | ~25 MB de PNG orphelins (WebP déjà servi en CSS) | `site/public/illustrations/*.png` | Supprimer → -25 MB bundle, zéro risque |
| WEB-2 | Contraste `--uz-text-4` 2.85:1 < AA 4.5:1 (systémique ~20 fichiers) | `site/.../tokens.css:18` | Assombrir le token |
| WEB-3 | Google Fonts bloquant + `iconify-icon` CDN jsdelivr | `BaseLayout.astro:53-58,93` | `display=swap`/self-host + `astro-icon` inline |

## Warnings notables (non bloquants)

- **`--without-obsidian-skills` documenté mais non implémenté** → ignoré silencieusement (`cmd/install.go`)
- **`biome.json` désynchronisé v1→v2** → lint TS cassé, `biome migrate` suffit
- **`depcruiser-protocol.md` non câblé** → spike ADOPT créé ce jour mais ni `ci-guard` ni `sargeras` ne le chargent
- **10 collisions d'ID VPS** dans `registry.json` (agents VPS id 0–16 partagent les IDs globaux, pas de namespace)
- **Sentinel bypass regex contournable** par toute commande contenant `SENTINEL_BYPASS=1` (`sentinel.sh:58`)
- **refusal-scope.sh** : `agent_name` non sanitisé → path traversal cache (`refusal-scope.sh:135`)

## Points positifs

- `selfupdate.go` : vérification SHA256 bien implémentée (modèle à généraliser)
- SQL paramétré dans `context-mode.sh`
- Fail-safe systématique des hooks Python (`except Exception: sys.exit(0)`)
- Validation slug `^auto-[a-z0-9-]+$` dans `auto-skill-generate.sh`
- Registry à jour : 77 entrées = 77 fichiers agents, aucun fantôme
- `@ulk/core` : meilleur package (8.5/10)

## Prochaines étapes recommandées

1. 🔴 **SEC-1 + SEC-2** (supply-chain) — la dette de risque la plus haute, fix mécanique
2. 🔴 **COD-1 + COD-2** (timeouts HTTP + parser YAML) — bugs runtime déterministes
3. 🔴 **ROS-1/2/3** (sweep agents archivés) — `grep` + corrections, rapide
4. 🟠 **WEB-1** (supprimer PNG orphelins) — -25 MB, zéro risque
5. 🟡 `biome migrate` + câbler `depcruiser-protocol.md`
