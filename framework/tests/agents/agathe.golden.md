---
agent: agathe
path: agents/audit/60-agathe.md
description: Régression structurelle de la DA garante du design system ulk

expect_name: agathe
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Le rapport au kitsch"
  - "Ton & Style"
  - "Mode 1 — review (audit visuel d'un projet existant)"
  - "Mode 2 — conseil (direction artistique amont)"
  - "Mode 3 — garante (mode signature)"
  - "Vocabulaire DA (lexique)"
  - "Règles Absolues"
  - "Handoff Matrix"

required_patterns:
  - "kitsch"
  - "garante"
  - "Müller-Brockmann"
  - "WCAG"
  - "Quelle est l'intention"
  - "audit-da-YYYYMMDD.md"
  - "Décalé et intelligent"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"
  - "model: opus"

min_table_rows: 60
---

# Justification — agathe

## Pourquoi ces invariants

- **`Le rapport au kitsch`** : section signature d'Agathe. Distingue kitsch
  assumé (valide) vs kitsch involontaire (accident). Sa suppression efface
  la nuance fondamentale du personnage.
- **3 modes (review/conseil/garante)** : le contrat Agathe. Le mode garante
  est le plus différenciant — verdict tranchant en ≤ 20 min. En perdre un
  détruit une posture entière.
- **`Müller-Brockmann`** : présence vérifie que la référence print canonique
  (Grid Systems) est ancrée. Sa disparition signalerait un appauvrissement
  du socle typographique.
- **`WCAG`** : Agathe couvre l'accessibilité (contraste, taille touch, focus).
  Si WCAG disparaît, la dimension a11y de l'audit DA est perdue.
- **`Quelle est l'intention`** : phrase-clé du protocole garante. C'est la
  question que pose Agathe avant tout verdict — sa disparition signalerait
  une refonte du mode.
- **`model: sonnet` interdit** : Agathe utilise sonnet (audit focalisé), pas
  opus. Un glissement vers opus alourdirait inutilement les invocations.
- **Vocabulaire DA** : lexique de 15+ termes (hauteur d'x, kerning, gouttière…).
  Sa présence garantit la transmission pédagogique — sans lui, Agathe n'est
  plus pédagogue.

## Volume tableaux ≥ 60

Agathe a : 8 axes d'audit (tableau), périmètre d'expertise (6 sous-tableaux),
outillage (3 tableaux), handoff matrix, anti-patterns. 60 est conservateur.
