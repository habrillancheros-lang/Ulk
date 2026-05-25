---
title: Audit Black Emperor — v6.0.0 multi-LLM
date: 2026-05-25
mode: audit-complet
commit: a6085f3
scope: livrable v6.0.0 (support Codex CLI · Gemini CLI · Mistral Vibe)
---

# Audit Black Emperor — v6.0.0 multi-LLM

> Mode `audit-complet` · 3 auditeurs parallèles (code · sécurité · cohérence multi-LLM)
> Cible : code livré en v6.0.0 (`export.go` + fichiers de contexte) — perf/a11y N/A (CLI + agents Markdown)

## Scores

| Axe | Score | Source |
|-----|-------|--------|
| Code Go | 7/10 | code-reviewer — 1 CRITICAL, 2 WARNING |
| Sécurité | 8.5/10 | ED-209 style — 0 CRITICAL, que des SUGGESTIONS |
| Cohérence multi-LLM | 6/10 | 2 CRITICAL (idempotence), 1 WARNING |
| Performance | N/A | pas d'app web (CLI + export HTML marginal) |
| Accessibilité | N/A | idem |

## Findings bloquants (🔴 CRITICAL)

### C1 — Troncature UTF-8 par byte slice → sortie corrompue
`framework/cli/cmd/export.go:170,173` — `desc[:87]` et `inv[:37]` coupent au byte, pas au rune. Sur l'agent `frodo` (invocation « audit générationnel »), la coupe tombe au milieu d'un `é` (`0xC3 0xA9`) → `U+FFFD` (caractère de remplacement) dans `AGENTS.md`. `go build`/`vet`/tests passent car aucun test n'inspecte le contenu tronqué.
**Fix** : `[]rune(s)` puis slice sur runes (ou `utf8` rune-safe).

### C2 — Export non-idempotent : AGENTS.md / GEMINI.md édités à la main
`AGENTS.md` (pas de ligne « Auto-generated », contient `## Qu'est-ce qu'ulk ?` + arbre de fichiers + section CLIs) et `GEMINI.md` (arbre projet, workflow détaillé) sont **plus riches** que ce que produisent `buildAgentsMD` (export.go:122) et `buildGeminiMD` (export.go:271). Relancer `ulk export --target codex|gemini` **écraserait** ces versions enrichies par une version pauvre — viole l'invariant d'idempotence (`multi-provider-protocol.md:127`) et la promesse « régénérés depuis registry.json » (CLAUDE.md).
**Fix (2 options)** : soit aligner `buildAgentsMD`/`buildGeminiMD` sur le contenu enrichi (template complet), soit sortir ces 2 fichiers du périmètre `ulk export` et documenter qu'ils sont maintenus à la main.

## Findings importants (🟠 WARNING)

### W1 — `.vibe/agents/verify.toml` manquant (asymétrie Gemini 6 / Mistral 5)
`verify` est porté côté Gemini (`.gemini/agents/verify.md`) mais absent côté Mistral. `CLAUDE.md` (section Multi-LLM) annonce « 6 agents portés » sans nuance, et `multi-provider-protocol.md:173` liste verify comme prioritaire. Oubli probable.
**Fix** : créer `.vibe/agents/verify.toml` (parité) ou documenter la limitation Mistral.

### W2 — `exportCopyFile` : comparaison d'erreur fragile + duplication
`export.go:391` compare `rerr.Error() == "EOF"` (chaîne) au lieu de `errors.Is(rerr, io.EOF)`. Le repo utilise déjà `io.Copy` + `fsCopyFile` (`internal/installer/helpers.go:77`) — idiome de référence `selfupdate.go:148`.
**Fix** : remplacer la boucle manuelle par `io.Copy`, ou utiliser `errors.Is`.

## Findings mineurs (🟡 SUGGESTION)

- **S1** `export.go:183` — itération `range` sur map (catégories restantes) → ordre non-déterministe → diffs git bruités. Trier les clés.
- **S2** `export.go:233,327` — `os.ReadDir` en échec traité comme « absent » sans distinguer `ErrNotExist` d'un vrai I/O error (`EACCES` avalé). Tester `errors.Is(err, os.ErrNotExist)`.
- **S3** `export.go:91` — erreur de `out.Close()` ignorée (flush disque). Named return + check dans defer.
- **S4** mapping Codex `opus→o3` vieillissant (génération o4/GPT-5 courante) — aucun impact (jamais matérialisé dans AGENTS.md).
- **S5** `--output` non canonicalisé (path traversal théorique, risque quasi-nul : noms de fichiers constants, CLI locale).

## Points vérifiés sans problème

- Mapping modèles cohérent sur 5 sources (GEMINI.md, frontmatter .gemini, .toml, protocole, CLAUDE.md) vs alias `registry.json`.
- Fidélité des prompts portés (2b3 + 4 autres) — pas de dérive de comportement.
- Limite 32 KiB Codex respectée (AGENTS.md ≈ 13 KB).
- Aucun secret/token dans les artefacts versionnés (les matches `secret|token` sont des patterns de détection dans les prompts 2b3/sargeras — légitimes).
- `install.sh` : `set -euo pipefail`, variables quotées, pas d'`eval`, pas de `curl|bash`.
- 8 hooks : payload capturé via env var / heredoc single-quoted → pas d'injection shell.

## Verdict

**v6.0.0 a été taguée et publiée avec 3 findings 🔴/🟠 fonctionnels.** Aucun risque sécurité (8.5/10). Mais :
- **C1** corrompt activement la sortie (`frodo`) — la commande phare de la release produit de l'UTF-8 invalide.
- **C2** rend la commande `ulk export` destructrice sur les 2 fichiers racine.
- **W1** contredit la doc (« 6 agents portés »).

**Recommandation : patch `v6.0.1`** corrigeant C1 + C2 + W1 (et idéalement W2). Effort estimé : S (1 session).
