---
title: Khadgar — rename frontend-qa + mode walkthrough QA filmé
type: task
status: done
assigned: blackemperor
description: Renommage frontend-qa (02) → khadgar et ajout d'un 4ᵉ mode walkthrough (recette QA filmée via mb, rapport HTML), porté iso 1:1 de la recette Shubham Sharma
created: 2026-06-16
edited: 2026-06-16
priority: medium
effort: M
tags: [ulk, agents, frontend, khadgar, qa, walkthrough]
spec: v7
---

# Khadgar — rename + mode walkthrough

> L'auditeur frontend `frontend-qa` (02) devient **Khadgar** (persona, archiviste-mage de la
> Kirin Tor) et gagne un mode **walkthrough** : test QA joué en live, filmé, livré en rapport HTML.

## Contexte

Document source : `docs/ _inbox/Shubam - QA/` (recette QA de Shubham Sharma — « Installez Playwright et
laissez Claude Code prendre en charge vos tests »). Le format *test live filmé + rapport HTML* n'était
couvert par aucun agent ulk. Valeur retenue : le **format walkthrough**, pas l'outil `playwright-cli`
(**interdit** par la règle globale ulk). Porté au stack `mb`.

## Livré

### 1. Mode `walkthrough` (frontend/02-khadgar.md)

- Table de correspondance **`playwright-cli` → `mb`** (parité 1:1)
- Navigation démonstrative : highlight outline + **`mb move`** (vrai mousemove) + pauses 1 s
- Marqueur de chapitre = overlay 3 s (équiv. `video-chapter --duration=3000`)
- 6 chapitres : homepage/console · mobile burger · section interactive · audit liens HTTP · images lazy-load · rapport
- **Rapport HTML** auto-suffisant (header · 4 métriques · vidéo+chapitres · bugs à badges · ✅ · screenshots base64 · footer)
- Outputs : `docs/audits/walkthrough-<name>-YYYYMMDD.{html,webm}`

### 2. Renommage transverse `frontend-qa` → `khadgar`

- Fichier agent + golden (`khadgar.golden.md`) via `git mv` ; numéro 02, sphère `juges`, épithète conservés
- Sources vivantes : `bruce`, `_shared/*`, `frontend/*`, `.claude/rules/*`, `catalog.go`, `tools/{cli,skills}-registry.json`, `credits-manual.json`, site (`agent-icons.ts`, `skills.astro`)
- Régénérés : `registry.{json,md}`, `commands/`, `credits`, `managed-agents/`, `.gemini`/`.vibe`, `AGENTS.md`
- Nettoyage : 2 orphelins `managed-agents` d'agents archivés

### 3. Documentation de version

- `CHANGELOG.md` [Unreleased] — entrées Added (mode walkthrough) + Changed (rename)
- `README.md` § Agents — ligne « Évolutions récentes »
- Site Astro — collection `agents` lit `framework/agents/**` → pages `/agents/khadgar` + `/pantheon/khadgar` auto-générées au build

## Critères de done

- [x] Mode `walkthrough` iso 1:1 avec la recette (Playwright banni → `mb`)
- [x] Rename propagé, 0 occurrence `frontend-qa` vivante/générée (hors archives + skills tierces homonymes)
- [x] Golden 545/545 · cheatheet 30/30 · `go build` OK · registry 77 agents
- [x] CHANGELOG + README + site cohérents
- [ ] Commit + tag de version (à la main de l'utilisateur — non commité par défaut)

## Notes

- Compte d'agents **inchangé** (77) : rename, pas ajout — conforme à la règle d'or de gouvernance du roster.
- `CLAUDE.md` racine **non modifié** : Khadgar n'est pas un agent pivot ; la règle d'authoring interdit
  d'ajouter des descriptions d'agents en prose dans `CLAUDE.md` (budget < 2 500 tokens). La source de
  vérité reste `registry.{json,md}`.
- Occurrences `frontend-qa` conservées intentionnellement : archives/snapshots datés (mémoire historique),
  skills tierces vendorées homonymes (jeffallan, vercel), traçabilité `ex-frontend-qa` du golden.
