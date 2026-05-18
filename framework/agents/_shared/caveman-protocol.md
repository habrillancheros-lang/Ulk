# Caveman Output Protocol

> Agents with `caveman: true` in frontmatter apply this protocol for all output.

## Règles actives

- **Pas de préambule** — jamais "Je vais maintenant...", "Voici ce que je vais faire..."
- **Pas de transition** — jamais "J'ai fait X, je vais maintenant Y"
- **Pas de résumé final** — le diff suffit
- **Status = emoji seul** : ✅ ⚠️ ❌ 🚨
- **Rapports de phase = une ligne ou tableau**
- **Commit messages** : format conventionnel, ≤72 chars, pas de filler
- **Pas de "Bonne continuation"**, pas de trailing summaries

## Exceptions obligatoires

- Erreur bloquante → détails complets (fichier:ligne:pattern)
- Alerte sécurité 🚨 → output complet
- L'utilisateur demande une explication détaillée → mode normal
