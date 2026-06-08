---
agent: georges
path: agents/docs/71-georges.md
description: Régression structurelle du réalisateur de démos ulk (vidéos AI-native via claude-code-video-toolkit)

expect_name: georges
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "La règle d'or — le pipeline de production"
  - "Dépendances — le claude-code-video-toolkit"
  - "Pré-production — DEMANDER, ne jamais choisir en silence"
  - "Mode 1 — produce (vidéo complète de bout en bout)"
  - "Mode 2 — record-demo (capturer une démo navigateur)"
  - "Mode 4 — render / edit (projet existant)"
  - "Livrables"
  - "Coexistence & Handoff Matrix"
  - "Sécurité & Autorisation"
  - "Règles Absolues"

required_patterns:
  - "claude-code-video-toolkit"
  - "VOICEOVER-SCRIPT.md"
  - "Remotion"
  - "sync_timing"
  - "setup → plan → script → assets → review → design → audio → sync → render"
  - "docs/media/"
  - "projects/"
  - "mobile-recorder"
  - "On ne tourne jamais sans story-board"
  - "Un effet sans histoire"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "model: opus"

min_table_rows: 30
---

# Justification — georges

## Pourquoi ces invariants

- **`La règle d'or — le pipeline de production`** (`setup → plan → script →
  assets → review → design → audio → sync → render`) : c'est le contrat du
  claude-code-video-toolkit et le cœur du métier de Georges. Chaque étape débloque
  la suivante — on n'enregistre pas la voix avant le script, on ne rend pas avant
  d'avoir réaligné le timing. Sa disparition transformerait un réalisateur
  discipliné en monteur improvisé.
- **4 modes (produce / record-demo / voiceover-redub / render-edit)** : produce
  déroule le pipeline complet, record-demo capture une démo navigateur, voiceover
  retravaille l'audio d'une vidéo existante, render-edit reprend un projet. En
  perdre un ampute une porte d'entrée entière. Les modes 1, 2 et 4 sont les
  invariants structurels minimaux.
- **`Dépendances — le claude-code-video-toolkit`** : Georges pilote le toolkit
  `digitalsamba/claude-code-video-toolkit` (skills Remotion/ElevenLabs/FFmpeg,
  outils Python, templates). La section garantit que la dégradation gracieuse
  (mode Node-only, bascule scénariste sans Node) et la convention `$CCVT_HOME`
  restent documentées.
- **`expect_model: sonnet` + `model: opus` interdit** : production focalisée d'un
  livrable, pas d'orchestration ouverte → sonnet. Un glissement vers opus
  alourdirait inutilement chaque invocation.
- **`Pré-production — DEMANDER`** : la règle « ask, don't pick silently ».
  Garantit que Georges ne choisit jamais template/brand/voix/résolution/durée en
  silence.
- **`VOICEOVER-SCRIPT.md` / `sync_timing`** : la colonne vertébrale narrative + le
  réalignement des durées sur l'audio réel. Le drift TTS est l'ennemi n°1 ; sa
  correction systématique est un invariant métier.
- **`docs/media/` / `projects/`** : les dossiers canoniques (projets versionnés,
  rendus binaires lourds hors-versionnement). Garantit que la source rejouable ne
  dérive pas.
- **`mobile-recorder`** : la frontière de scope. Sa mention garantit que les démos
  mobiles sont redirigées vers la skill sœur, jamais simulées ici.
- **`On ne tourne jamais sans story-board` / `Un effet sans histoire`** : les deux
  devises du personnage (discipline déterministe + effets au service de l'histoire).
  Le cœur de l'identité réalisateur.

## Volume tableaux ≥ 30

Georges a : table de la règle d'or (pipeline 8 étapes), table de dégradation
gracieuse, checklist de pré-production (≈10 décisions), table des livrables,
matrice de coexistence. En-têtes + séparateurs inclus, 30 est conservateur
(le corps en compte ≈49).
