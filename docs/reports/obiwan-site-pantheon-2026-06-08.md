# Rapport produit — Refonte site ulk : le Panthéon
> Chief Product Officer : Obi-Wan · 2026-06-08 · Mode `advise`

## Recadrage fondateur

**ulk est un framework de product builders, pas de développeurs.**
Ce positionnement change tout à l'architecture du site. Un dev cherche la commande exacte.
Un product builder cherche d'abord à comprendre *ce que l'outil peut pour lui*, puis il choisit ses armes. Le site doit parler aux deux — mais c'est le product builder qui ouvre la porte.

---

## Le problème actuel (en une phrase)

Le site est un catalogue honnête mais muet : 98 cartes qui s'abattent d'un coup, pas de récit, pas de « pourquoi ulk », et une fiche agent piégée dans une modale qu'on ne peut pas partager.

---

## La thèse

Le concept de panthéon n'est pas une lubie esthétique : c'est la réponse architecturale exacte à trois problèmes simultanés.

| Problème | Ce que le panthéon apporte |
|---|---|
| 98 agents plats, illisibles | Hiérarchie divine (souverains → sphères → esprits) |
| Pas de taxonomie navigable | 9 Sphères de pouvoir (domaines fonctionnels renommés) |
| Aucune mémorabilité | Identité narrative unique sur un marché d'outils qui se ressemblent |

Le matériau est déjà là : les agents *portent déjà des noms de dieux et de héros*. On ne plaque pas un thème — on révèle une structure latente.

---

## Arbitrage fondateur — Panthéon œcuménique (Voie B)

Assumer le syncrétisme (Thor + Picsou + Gandalf + Stark). La cohérence vient des **Sphères de pouvoir** (domaines abstraits), pas des origines des noms. L'épithète de chaque dieu arase les différences mythologiques.

Voie A (mythologie unique, tout renommer) : **rejetée** — détruirait l'identité existante.

---

## Les 9 Sphères de pouvoir

| Sphère | Domaine | Agents principaux |
|---|---|---|
| **Les Souverains** | Orchestration, commandement | bruce, blackemperor, thor, loki, lovecraft |
| **Les Oracles** | Stratégie, conseil, contradiction | obiwan, tony, rodin, benjamin, astride |
| **Les Forgerons** | Build, création, fabrication | brique, stark, steve, fluke, happy, georges |
| **Les Juges** | Audit, sécurité, jugement | sargeras, ed209, vision, harper, harvey, frodo |
| **Les Scribes** | Documentation, mémoire | shuri, strange, friday, agamotto |
| **Les Gardiens** | Contexte, hygiène, sentinelle | gandalf, xavier, godspeed, 2b3 |
| **Les Messagers** | Sync, déploiement, ponts | bifrost, brigitte, deploy-*, routine |
| **Les Intendants** | Infrastructure (le monde souterrain) | les 17 VPS |
| **Les Économes** | Coûts, trésor | picsou, killbill, cutkiller |

---

## 4 Paris UX/UI (sans piste graphique)

### Pari 1 — Fiches deep-linkables `/pantheon/bruce`
Tuer la modale. Chaque dieu = une page partageable. Structure : épithète · sphère · rang · rituels d'invocation · alliances.

### Pari 2 — La double porte d'entrée
« Montre-moi le Panthéon » (exploration narrative) vs « Je sais ce que je cherche » (index filtrable). Toujours double lecture : « Les Juges » / « Audit & Sécurité » en sous-titre.

### Pari 3 — La carte des alliances (graphe relationnel)
Les handoffs entre agents = alliances divines visibles. SVG progressif, jamais sur le chemin critique. L'index filtrable reste le filet.

### Pari 4 — Dieux éternels, dieux mortels
Le champ `durability` existe déjà. 90 amplificateurs = éternels. 4 compensateurs = mortels (gandalf, code-graph…). Afficher le `sunset_when` : honnêteté radicale comme argument de confiance.

---

## Séquence recommandée

1. Valider les 9 Sphères + ajouter champ `sphere` dans `registry.json`
2. Fiches deep-linkables + index filtrable **(Paris 1 & 2 — priorité absolue)**
3. Couche durabilité (Pari 4) — données existantes, effort minimal
4. Carte des alliances (Pari 3) — en dernier, en option

---

## Risques

| Risque | Mitigation |
|---|---|
| Perçu comme gadget par les devs | Double lecture systématique + index technique toujours à un clic |
| Dette éditoriale (98 épithètes) | Shuri (01) + minitel (67) sur le corpus de copy |
| Complexité technique Pari 3 | SVG progressif optionnel, jamais chemin critique |

---

> Enchaînements : Agathe (60) → direction artistique cohérente · Stark (58) → design system à la hauteur
