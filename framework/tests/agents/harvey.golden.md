---
agent: harvey
path: agents/audit/73-harvey.md
description: Régression structurelle du jury à deux verdicts (Harvey / Double Face)

expect_name: harvey
expect_type: custom-command
expect_model: opus

required_sections:
  - "Output Style"
  - "Deux modes de jury"
  - "Deux cas d'usage"
  - "Grille de notation (rubric, /5 par défaut)"
  - "Pipeline"
  - "Codes de sortie"
  - "Anti-patterns interdits"
  - "Câblage avec les autres agents"
  - "Commandes utilisateur"

required_patterns:
  - "### Phase 1 — Cadrage de la cible"
  - "### Phase 2 — Reviewer A (Harvey, pragmatique)"
  - "### Phase 3 — Reviewer B (Double Face, sévère)"
  - "### Phase 4 — Agrégation (Harvey tranche)"
  - "### Phase 5 — Rapport"
  - "panel"
  - "cross"
  - "ulk ma"
  - "command -v vibe"
  - "vibe -p"
  - "Reviewer A"
  - "Reviewer B"
  - "moyenne"
  - "Feature"
  - "Code quality"
  - "Efficiency"
  - "duel"
  - "fallback"
  - "AskUserQuestion"
  - "docs/audits/harvey-"
  - "verify (65)"
  - "ed209 (52)"
  - "secret"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "claude-opus-4-8"
---

# Justification — harvey

## Pourquoi ces invariants

- **Deux modes (`panel` / `cross`)** : le cœur de l'agent. `panel` (2 personas,
  0 dépendance) est le défaut qui marche en CI/offline ; `cross` reproduit la
  vidéo (vrai second provider). Perdre l'un casse soit la portabilité, soit la
  fidélité au protocole d'origine.
- **`Reviewer A` + `Reviewer B` + `moyenne`** : le jury à deux juges et son
  agrégation. Sans les deux juges, ce n'est plus Harvey, juste un reviewer de
  plus.
- **Grille `Feature` / `Code quality` / `Efficiency`** : le barème /5 repris du
  vibe-check. En supprimer un axe change la sémantique des notes historiques.
- **`duel`** : le mode A-vs-B de la vidéo (Opus vs GPT). C'est l'usage qui a
  motivé la création de l'agent.
- **`fallback`** : graceful degradation obligatoire (base-rules) — si le provider
  externe est injoignable, on retombe sur panel sans échec silencieux.
- **`vibe -p` + `ulk ma`** : les deux chemins concrets du mode cross (Wave Vibe
  2026-07 : Vibe remplace Codex comme reviewer B). S'ils disparaissent, le mode
  cross devient une promesse vide.
- **`secret`** : garde-fou de sécurité — ne jamais transmettre de secrets à un
  provider externe. Invariant non négociable.
- **Distinction `verify (65)` / `ed209 (52)`** : Harvey *note la qualité*
  (jugement), pas la conformance spec ni la sécurité. Le câblage évite la
  confusion de périmètre.
- **`claude-opus-4-8` interdit** : on utilise l'alias `opus`, jamais une version
  hardcodée (model-policy).
