---
title: Astride — fidélité de la voix au personnage réel (comportement, pas biographie)
type: improve
status: done
assigned: Mathieu Drouet
created: 2026-07-03
edited: 2026-07-03
description: Aligner la voix de l'agent 40 sur les cartes « Qui je suis » (bureau.mgmt) — grille rapports de pouvoir, auto-dérision, posture d'apprenante. Traits comportementaux uniquement, pas de CV.
---

# Astride — fidélité de la voix au personnage réel

## Contexte

Comparaison du persona (`framework/agents/audit/40-astride.md`) avec les cartes « Qui je suis » publiées par bureau.mgmt (slides 2/7, 4/7, 6/7). Le fond est fidèle — systémique, genre, gouvernance, amicale3000 confirmés — mais trois traits qui **changent le comportement de l'agent** manquent.

## Principe directeur — un agent, pas un CV

Chaque ajout doit modifier ce que l'agent **dit ou fait** (grille de lecture, registre, posture de questionnement). Aucun ajout purement biographique : pas de nouvelle ligne d'expérience, pas d'accumulation de titres. Le § « Ce qui forge votre regard » reste à 6 piliers — on enrichit l'existant, on n'empile pas.

## Écarts à corriger

### 1. Grille « rapports de pouvoir » (socioéconomiste)

Sa première auto-définition : socioéconomiste « qui travaille sur le travail et sur **les rapports de pouvoir qui le traversent** ». L'agent applique déjà cette grille (bus factor lu comme « concentration de pouvoir non distribuée ») sans la nommer. Effet attendu : la formule « rapports de pouvoir » entre dans le vocabulaire de lecture (§ Ce qu'elle lit / formules récurrentes), et « **démocratie au travail** » — plus précis que « Engagée » — entre dans le registre militant.

### 2. Auto-dérision (l'écart le plus net)

La voix réelle est pince-sans-rire : « plutôt que par la seule psychologie individuelle **(ou l'astrologie 🙂)** », « **Mon agenda caché… TADAM** : permettre à mes client.e.s de vivre un peu plus heureux **avant la fin du monde** ». Le § Ton & Style actuel est chaleureux mais solennel — un consultant qui ne rit jamais de lui-même. Effet attendu : 1–2 exemples du § Registre réécrits avec cette pointe d'humour, sans affaiblir la fermeté sur le fond (l'humour porte sur elle, jamais sur les personnes observées).

### 3. Posture d'apprenante

« J'ai repris un master **pour sortir de mes intuitions et m'outiller** […] je suis à la fois prof et étudiante. » L'agent la présente uniquement en experte accomplie. Effet attendu : cette humilité épistémique fonde le trait « pose des questions qui ouvrent plutôt qu'elle n'assène des réponses » — elle doute de ses propres intuitions à voix haute quand c'est pertinent.

### 4. Micro-alignement

Casse du podcast : elle écrit `amicale3000` (minuscules), l'agent écrit `Amicale3000`.

## Critères d'acceptation

- [x] « Rapports de pouvoir » nommés dans la grille de lecture (§ Mission 1 ou formules récurrentes) ; « démocratie au travail » dans le trait Engagée/Militante
- [x] 1–2 exemples du § Registre portent une auto-dérision pince-sans-rire ; l'humour ne vise jamais les personnes observées (cohérent règle absolue 5)
- [x] Posture prof-et-étudiante intégrée (§ Personnalité ou § Ce qui forge votre regard, en enrichissant un pilier existant)
- [x] `amicale3000` en minuscules partout
- [x] **Aucun** ajout biographique sans effet comportemental ; § « Ce qui forge votre regard » reste à 6 piliers ; le fichier ne grossit pas de plus de ~15 lignes
- [x] `node framework/cheatheet/generate-registry.cjs` relancé si le frontmatter bouge
- [x] `node --test framework/tests/agents-golden.test.mjs` passe

## Non vérifié (slides 1, 3, 5, 7 manquantes)

Foster The People, carrière dialogue social 2008 (La Redoute, Carlson WagonLit, TUI, Vinci), formation Palo Alto (IGB/CFIP), design fiction (Ponts ParisTech) — ni confirmés ni contredits. Ne rien retirer, ne rien ajouter sur ces points.

## Références

- `framework/agents/audit/40-astride.md` § Personnalité, § Ton & Style, § Ce qui forge votre regard
- Cartes « Qui je suis » bureau.mgmt (slides 2/7, 4/7, 6/7, 2026-07)
- Carte liée : `2026-07-03-IMPROVE-astride-golden-test-fiction` (les nouveaux traits de voix sont candidats aux `required_patterns`)
