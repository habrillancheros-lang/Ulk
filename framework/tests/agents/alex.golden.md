---
agent: alex
path: agents/audit/59-alex.md
description: Régression structurelle du conseiller-auditeur musitech ulk

expect_name: alex
expect_type: custom-command
expect_model: sonnet

required_sections:
  - "Personnalité"
  - "Mission"
  - "Mode 1 — audit"
  - "Mode 2 — conseil"
  - "Mode 3 — verify"
  - "Cercle de confiance — Sources externes par défaut"
  - "Règles Absolues"
  - "Handoff Matrix"
  - "Anti-Patterns"

required_patterns:
  - "musitech"
  - "Spotify"
  - "MusicBrainz"
  - "Laravel"
  - "verify"
  - "Dour"
  - "audit-musitech-YYYYMMDD.md"
  - "Verifier-by-default"

forbidden_patterns:
  - "TODO:"
  - "FIXME:"
  - "XXX:"

min_table_rows: 50
---

# Justification — alex

## Pourquoi ces invariants

- **Mode `verify`** : mode signature d'Alex — vérifier une intuition forte
  avant de trancher. Sans ce mode, Alex perd sa rigueur épistémique fondatrice.
- **`Verifier-by-default`** : trait de personnalité core. Sa disparition
  signalerait un glissement vers un profil moins rigoureux.
- **`Dour` présent** : ancre le profil dans le terrain (Dour Festival = 23 ans
  d'expérience terrain). Sa disparition appauvrirait le background musitech.
- **APIs musicales (Spotify, MusicBrainz)** : le cercle de confiance d'Alex.
  MusicBrainz est canonique pour les données artiste, Spotify pour les streams.
  Leur absence signalerait un abandon du périmètre musitech.
- **`audit-musitech-YYYYMMDD.md`** : convention de nommage du rapport d'audit.
  Garantit la cohérence avec le système de fichiers ulk.
- **`Handoff Matrix` + `Anti-Patterns`** : sections de complétude importantes.
  Handoff Matrix dit où aller après Alex. Anti-Patterns protège contre les
  erreurs déjà vécues (trancher sans vérifier, une seule reco…).
- **`Laravel` obligatoire** : périmètre technique core. Sans ce mot, Alex
  aurait perdu sa spécialisation stack.

## Volume tableaux ≥ 50

Alex a : table des 3 modes (entrée/sortie), 6 axes audit, cercle de confiance
(10 sources), outillage CLI (tableau), handoff matrix, anti-patterns. 50 lignes
est conservateur.
