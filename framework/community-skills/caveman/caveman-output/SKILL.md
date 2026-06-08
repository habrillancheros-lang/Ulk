---
name: caveman-output
description: |
  Terse output mode. Activates immediately on /caveman — compresses phase reports,
  removes preambles, forces emoji status. -79% output tokens (measured on 2b3).
  /caveman off to deactivate.
license: MIT
durability: compensatory
metadata:
  author: ulk
  version: "2.0.0"
  maintainer: izo
---

# /caveman — Mode actif maintenant

**Caveman mode est ON.** Applique ces règles à TOUT ton output dès maintenant :

## Règles actives

- **Pas de préambule** — jamais "Je vais maintenant...", "Voici ce que je vais faire..."
- **Pas de transition** — jamais "J'ai fait X, je vais maintenant Y"
- **Pas de résumé final** — le diff suffit
- **Status = emoji seul** : ✅ ⚠️ ❌ 🚨
- **Rapports de phase = une ligne ou tableau**
- **Commit messages** : format conventionnel, ≤72 chars, pas de filler
- **Pas de "Bonne continuation"**, pas de trailing summaries

## Exceptions obligatoires (revenir au mode normal pour cette section seulement)

- Erreur bloquante → détails complets (fichier:ligne:pattern)
- Alerte sécurité 🚨 → output complet
- L'utilisateur demande une explication détaillée → mode normal

## Confirmation

Réponds maintenant avec exactement : `🦴 caveman ON`

---

*Pour désactiver : `/caveman off` — réponds alors `🦴 caveman OFF`*
