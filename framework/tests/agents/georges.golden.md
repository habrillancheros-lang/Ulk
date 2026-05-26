---
agent: georges
path: agents/docs/71-georges.md
description: Régression structurelle du réalisateur de démos ulk (screencasts macOS via desktop-recorder)

expect_name: georges
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "La règle d'or — `explore → screenplay → dry-run → record → edit → export`"
  - "Dépendances — la skill `desktop-recorder` + le CLI `deskagent`"
  - "Pré-tournage — DEMANDER, ne jamais choisir en silence"
  - "Mode 1 — record (tourner une démo de bout en bout)"
  - "Mode 2 — explore (repérage seul → screenplay)"
  - "Mode 3 — edit (post-prod sur un raw existant)"
  - "Livrables"
  - "Coexistence & Handoff Matrix"
  - "Sécurité & Autorisation"
  - "Règles Absolues"

required_patterns:
  - "desktop-recorder"
  - "deskagent"
  - "screenplay.json"
  - "explore → screenplay → dry-run → record → edit → export"
  - "dry-run"
  - "Apple Silicon"
  - "ulk skills update"
  - "docs/media/"
  - "mobile-recorder-skill"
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

- **`La règle d'or — explore → screenplay → dry-run → record → edit → export`** :
  c'est le contrat de la skill `desktop-recorder` et le cœur du métier de Georges.
  Sa disparition transformerait un réalisateur discipliné en preneur de vues
  improvisé — exactement ce que la skill interdit (« jamais observer-puis-décider
  pendant la prise »).
- **3 modes (record / explore / edit)** : record déroule le pipeline complet,
  explore s'arrête au story-board (et sert de repli sur plateforme non supportée),
  edit retravaille un raw existant sans re-piloter l'app. En perdre un ampute une
  porte d'entrée entière.
- **`Dépendances — la skill desktop-recorder + le CLI deskagent`** : Georges porte
  une double dépendance (skill Markdown fetchable + CLI natif macOS). La section
  garantit que la dégradation gracieuse (scénariste si pas de macOS) et les
  commandes d'install (`ulk skills update`, `brew install mobai-app/tap/deskagent`)
  restent documentées.
- **`expect_model: sonnet` + `model: opus` interdit** : production focalisée d'un
  livrable, pas d'orchestration ouverte → sonnet. Un glissement vers opus
  alourdirait inutilement chaque invocation.
- **`Pré-tournage — DEMANDER`** : la règle « ask, don't pick silently » de la skill.
  Garantit que Georges ne choisit jamais fond/layout/résolution/durée en silence.
- **`Apple Silicon` / `deskagent`** : le gate plateforme dur. Sa présence force la
  vérification macOS 14+ Apple Silicon au démarrage et la bascule scénariste sinon.
- **`docs/media/` / `screenplay.json`** : la source de vérité versionnée + le
  dossier de sortie canonique. Garantit que le script rejouable ne dérive pas et
  que les rendus binaires lourds ne sont pas versionnés par accident.
- **`mobile-recorder-skill`** : la frontière de scope (desktop/web macOS only).
  Sa mention garantit que les démos mobiles sont redirigées, jamais simulées.
- **`On ne tourne jamais sans story-board` / `Un effet sans histoire`** : les deux
  devises du personnage (discipline déterministe + effets au service de l'histoire).
  Le cœur de l'identité réalisateur.

## Volume tableaux ≥ 30

Georges a : table de la règle d'or (6 étapes), table de dégradation gracieuse
(4 cas), checklist pré-tournage (10 décisions), table des livrables (6 fichiers),
matrice de coexistence (7 agents). En-têtes + séparateurs inclus, 30 est conservateur.
