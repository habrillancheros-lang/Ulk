# RAG — Retrieval-Augmented Generation

**Date d'ouverture** : 2026-04-28
**Statut** : Recherche / veille
**Contexte** : Évaluation des approches RAG pour les projets ulk (mdr 61, Tony 50, Strange 16)

---

## Pourquoi ce dossier

Le RAG est mentionné dans 2 fichiers source du framework (`61-mdr.md`, `_shared/strange-prompt-mode.md`) sans aucun protocole partagé ni guide de référence (le 3ᵉ hit, `commands/agents/mdr.md`, est auto-généré depuis `61-mdr.md`). Ce dossier centralise la veille et les retours d'expérience pour alimenter :

- Les recommandations de stack faites par **Tony (50)** quand un projet implique de la donnée externe / contexte injecté
- L'évaluation de complexité technique faite par **mdr (61)** ("Trivial RAG simple / Modéré fine-tuning / Lourd agent multi-étapes")
- Les questions de reverse-engineering de prompt par **Strange (16)** ("RAG ou contexte injecté ?")

Pas (encore) de protocole `_shared/rag-protocol.md` ni d'agent dédié — ouverture si la veille fait émerger un pattern stable.

---

## Index

| Fichier | Sujet | Verdict |
|---------|-------|---------|
| [`obsidian-pitfalls.md`](./obsidian-pitfalls.md) | Obsidian comme RAG "10 minutes" | À éviter en production |

---

## À approfondir

- Comparatif RAG vs fine-tuning vs agent multi-étapes (alimente mdr 61 grille de complexité)
- Patterns d'ingestion / chunking / embedding par type de doc
- Normalisation des entités (problème central remonté par la veille)
- Coût à l'échelle (saturation contexte, latence, dollars)
- Modèle de données minimum pour usage multi-utilisateur
