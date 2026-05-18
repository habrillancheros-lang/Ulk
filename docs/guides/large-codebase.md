---
title: Grands codebases — Stratégies token pour monorepos > 100K LOC
type: guide
tags: [tokens, large-codebase, zilliz, monorepo, guide, INTG-016]
created: 2026-04-29
updated: 2026-04-29
status: active
scope: "option avancée — non intégrée au core ulk"
---

# Grands codebases — Guide token

> Ce guide s'adresse aux projets dépassant **~50–100K LOC**. En deçà, les outils natifs ulk suffisent.
> Claude Context (Zilliz) est documenté ici comme option avancée — **non intégrée au core ulk** (spec § 16.2.8 : verdict *observe*).

---

## 1. Le problème à cette échelle

| Signal | Seuil indicatif |
|--------|----------------|
| `/symbols` retourne systématiquement 0 (trop de barrel files) | > 30K LOC |
| Context Mode intercepte mais le pointeur lui-même est coûteux | > 50K LOC |
| Sargeras / Vision mettent > 3 min et saturent le contexte | > 80K LOC |
| `git grep` ou `Glob` suivi de `Read` vide le budget en 2 tours | > 100K LOC |

À cette taille, la stratégie ulk native (lire + grep + /symbols) charge trop de tokens par exploration. Il faut **pré-indexer** la codebase et ne récupérer que les fragments pertinents.

---

## 2. Outils natifs ulk — suffisants jusqu'à ~50K LOC

Avant de considérer Zilliz, épuiser ces leviers. Voir `docs/guides/token-optimization.md` pour les détails.

| Levier | Gain | Limite |
|--------|------|--------|
| `/symbols view <fichier> <fn>` | −43–74% lecture fichier | Inutile sur fichiers barrel |
| `rtk proxy <cmd>` | −60–90% output commandes | N'aide pas pour l'exploration |
| Context Mode (`--with-context-mode`) | −$8–24/mois output | Ne réduit pas les inputs |
| Sub-agents (règle 3) | Contexte propre | Sous-agents lisent quand même les fichiers |
| `/compact` proactif à 50% | Libère le contexte | Ne remplace pas la recherche ciblée |

**Règle de décision** : si un agent doit lire > 20 fichiers pour comprendre l'impact d'un changement → l'approche fichier-par-fichier est épuisée. Passer au niveau suivant.

---

## 3. Claude Context (Zilliz) — option avancée

### Principe

Claude Context indexe la codebase dans une base vectorielle (Milvus/Zilliz). À chaque requête Claude Code, au lieu de grepper des fichiers, le MCP server effectue une **recherche hybride** (BM25 lexical + dense embeddings) et retourne uniquement les 3–10 fragments les plus pertinents.

```
Question : "Où est géré le refresh token ?"
    ↓ embedding + BM25
Résultat : 4 fragments (auth/token.ts:42, middleware/auth.ts:18, ...)
    ↓ contexte Claude
Réponse ciblée sans charger 200 fichiers
```

**Gain annoncé** : −40% coût session sur grands monorepos.

### Deux modes de déploiement

#### Mode cloud (Zilliz Cloud)

```bash
# 1. Créer un cluster sur https://cloud.zilliz.com (Free tier : 2 collections, 1M vecteurs)
# 2. Récupérer l'URI et le token API
# 3. Configurer le MCP server
claude mcp add zilliz-context \
  --env ZILLIZ_URI="https://in03-xxx.api.gcp-us-west1.zillizcloud.com" \
  --env ZILLIZ_TOKEN="xxx" \
  -- npx @zilliz/claude-context-server

# 4. Indexer la codebase (1 fois, puis incrémental sur git hook)
npx @zilliz/claude-context-cli index --path . --collection ulk-codebase
```

**Trade-offs** :
- ✅ Aucune infra locale à gérer
- ✅ Free tier suffisant pour < 1M chunks
- ⚠️ Code source envoyé vers Zilliz Cloud — **incompatible avec projets confidentiels**
- ⚠️ Latence réseau sur chaque requête (~200–500ms)

#### Mode local (Milvus standalone)

```bash
# 1. Démarrer Milvus via Docker
docker run -d --name milvus-standalone \
  -p 19530:19530 -p 9091:9091 \
  -v $(pwd)/milvus-data:/var/lib/milvus \
  milvusdb/milvus:latest standalone

# 2. Configurer le MCP en local
claude mcp add zilliz-context \
  --env MILVUS_URI="http://localhost:19530" \
  -- npx @zilliz/claude-context-server

# 3. Indexer
npx @zilliz/claude-context-cli index --path . --collection ulk-codebase
```

**Trade-offs** :
- ✅ Code source reste local — compatible projets confidentiels
- ✅ Latence < 20ms (local)
- ⚠️ Docker requis + ~2 GB RAM pour Milvus
- ⚠️ Indexation initiale : 5–30 min selon taille

### Maintenance de l'index

```bash
# Ré-indexer après merge (à mettre dans un git hook post-merge)
npx @zilliz/claude-context-cli index --path . --collection ulk-codebase --incremental

# Hook post-merge simple
echo '#!/bin/sh
npx @zilliz/claude-context-cli index --path . --incremental --silent' \
  > .git/hooks/post-merge && chmod +x .git/hooks/post-merge
```

---

## 4. Code Review Graph — alternative légère

> Ref : spec § 16.2.3 · Source : [tirth8205/code-review-graph](https://github.com/tirth8205/code-review-graph)
> Verdict ulk : **adapt** (P2) — benchmark vs Zilliz non fait.

Approche différente : construit un **graphe de dépendances** (imports, appels, types) au lieu d'embeddings vectoriels. Plus léger que Milvus, moins précis sur la recherche sémantique.

```bash
npx code-review-graph index --path .
npx code-review-graph query "refresh token handling"
```

**Quand préférer** : exploration de chaînes de dépendances (qui appelle quoi) plutôt que recherche sémantique (où est gérée telle feature).

---

## 5. Tableau de décision

| Taille projet | Approche recommandée |
|---------------|---------------------|
| < 10K LOC | Outils natifs ulk (`/symbols`, RTK, sous-agents) |
| 10–50K LOC | Outils natifs ulk + Context Mode + règles hygiène contexte |
| 50–100K LOC | Natif ulk + Code Review Graph (graphe dépendances) |
| > 100K LOC (non confidentiel) | Zilliz Cloud (free tier) + natif ulk |
| > 100K LOC (confidentiel) | Milvus local + natif ulk |
| Monorepo multi-langages > 500K LOC | Zilliz + agents spécialisés par sous-module |

---

## 6. Pourquoi Claude Context n'est pas dans le core ulk

1. **ROI insuffisant** sur les projets ulk-typés (< 50K LOC en moyenne)
2. **Infra lourde** : Docker + Milvus pour le mode local
3. **Privacy** : le mode cloud envoie le code source vers Zilliz
4. **Maintenance** : index à ré-indexer sur chaque merge
5. **Recouvrement** : `/symbols` + Context Mode couvrent 80% du besoin à moindre coût

> Si Zilliz devient pertinent pour votre projet, ouvrir une issue pour envisager un flag `--with-zilliz` dans `install.sh`.

---

## Références

| Ressource | Contenu |
|-----------|---------|
| `docs/07-spec/spec.md` § 16.2.8 | Analyse comparative Claude Context |
| `docs/guides/token-optimization.md` | Tous les leviers ulk natifs |
| `docs/research/spike-token-savior.md` | Mesures /symbols (alternative légère) |
| [Zilliz Cloud](https://cloud.zilliz.com) | Free tier · 2 collections · 1M vecteurs |
| [Milvus Standalone](https://milvus.io/docs/install_standalone-docker.md) | Déploiement local Docker |
| [tirth8205/code-review-graph](https://github.com/tirth8205/code-review-graph) | Graphe dépendances (alternative) |
