---
title: "ULK-245 — Accountability data status"
date: 2026-05-15
status: waiting-data
---

# ULK-245 — Statut données accountability

Pas assez de données (0 entrées). Relancer dans 2 semaines.

Le fichier `.ulk-reports/accountability.jsonl` n'existe pas encore sur ce repo.
L'accountability hook est opt-in : activer avec `./install.sh --with-accountability`.

Le script de détection `framework/tools/detect-patterns.py` (P1+P4) est livré et
validé sur données synthétiques (cf. spike Phase 4). Il sera opérationnel dès que
le JSONL contient ≥ 30 entrées.
