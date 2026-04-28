# Note de veille : Obsidian comme RAG "10 minutes" — pièges en production

**Date** : 2026-04-28
**Source** : YouTube — [https://www.youtube.com/watch?v=lxW-JUV1x_o](https://www.youtube.com/watch?v=lxW-JUV1x_o)
**Format source** : vidéo (~20 min)
**Verdict** : **À éviter en production**, OK pour expérimentation perso à petite échelle

---

## TL;DR

Construire un RAG en 10 minutes avec Obsidian (graph de notes + plugin) marche sur une démo, casse en production. Les problèmes sont structurels (normalisation, saturation de contexte, coût, qualité de récupération) — pas des bugs ponctuels.

---

## Points clés (timestamps)

### [00:00] Promesse vs réalité
La vidéo part du tutoriel "RAG en 10 minutes avec Obsidian" et alerte sur les pièges côté entreprise. Un système robuste demande de la conception, pas un plugin posé sur un vault.

### [00:11] Test sur documents réels
Auteur teste Obsidian sur des documents spécifiques pour mesurer la qualité des relations entre notes. **Les clusters générés ne sont pas toujours pertinents** → la récupération d'info en pâtit dès l'amont.

### [07:20] Comparaison RAG classique
Réponses parfois imprécises ou complètement hors sujet. **Risque d'hallucination dès la phase de récupération** (avant même la génération), parce que les documents remontés ne sont pas les bons.

### [07:22] Échelle et coût
- **À petite échelle** : utilisable
- **À grande échelle** : coût de gestion + saturation de contexte → la performance du LLM se dégrade

### [13:00] Normalisation des entités
Les entités créées automatiquement par Obsidian ne sont pas normalisées :
- Mêmes concepts apparaissent sous plusieurs noms
- Relations incorrectes dans le graph
- Recherche peu précise

C'est le **problème central** : pas de canonical form → graph pollué.

### [20:24] Modèle de données
Insistance sur la nécessité d'un **modèle de données clair** pour l'ingestion et la structuration. Indispensable en contexte pro multi-utilisateur. Sans ce socle, on accumule de la dette qui rend le RAG inexploitable.

---

## Implications pour ulk

### Pour Tony (50) — recommandations de stack

Quand un brief mentionne "chatbot sur nos docs", "Q&A interne", "assistant qui connaît notre base de connaissance" :

- **Ne pas recommander** un setup Obsidian + plugin RAG, même en MVP, si le projet vise > 1 utilisateur ou > quelques centaines de docs
- **Demander explicitement** : volume cible, nombre d'utilisateurs concurrents, exigence de précision, tolérance hallucination
- **Pousser pour un modèle de données** dès le brief : entités, relations, source of truth, normalisation

### Pour mdr (61) — grille de complexité

Affiner la dimension "Complexité technique → Trivial (RAG simple)" :

| Sous-niveau | Description | Effort réel |
|-------------|-------------|-------------|
| Trivial démo | Plugin Obsidian / LangChain quickstart | Heures, casse en prod |
| Modéré pro | Pipeline ingestion + chunking + embedding store + reranker | Semaines |
| Lourd entreprise | + normalisation entités + multi-tenant + observabilité + évaluation continue | Mois |

### Pour Strange (16) — reverse-engineering

Quand on suspecte du RAG dans un système tiers, cocher les signaux :

- Réponses inconsistantes sur le même sujet → sources variables
- Hallucination structurée (cite des "documents" inventés) → mauvaise récupération en amont
- Contexte qui semble se diluer sur des questions précises → saturation

---

## À approfondir (TODO veille)

- [ ] Trouver des benchmarks chiffrés sur la dégradation par saturation de contexte
- [ ] Patterns concrets de normalisation d'entités (LLM-assisted vs règles)
- [ ] Évaluation continue d'un RAG en prod (golden set, drift de qualité)
- [ ] Comparatif coût RAG vs fine-tuning sur volume de requêtes typique ulk

---

## Liens à archiver

- Vidéo source : [https://www.youtube.com/watch?v=lxW-JUV1x_o](https://www.youtube.com/watch?v=lxW-JUV1x_o)
