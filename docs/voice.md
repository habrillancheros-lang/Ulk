---
title: Voice & Tone — ulk
tags: [voice, ux-writing, ulk]
doc-mode: faru
---

# Voice & Tone — ulk

> Source de vérité copy pour toutes les surfaces ulk.
> Maintenu par minitel (67). Toute décision de copy structurante → `## Changelog`.

---

## Politique linguistique

**Full bilingue — une langue par surface, jamais deux sur le même écran.**

| Surface | Langue | Raison |
|---------|--------|--------|
| Site (`site/src/`) | EN | Audience internationale dev |
| CLI Go (stdout, stderr) | EN | Convention outillage CLI |
| Status-board TUI | EN | Outil dev, cohérence CLI |
| Agents — fichiers de définition | FR | Langue de l'équipe |
| Agents — output vers l'utilisateur | FR | Conversation FR-first |
| Docs internes (`docs/`, `CLAUDE.md`) | FR | Langue de l'équipe |
| `docs/copy/` (livrables minitel) | FR + EN | Deux colonnes parallèles |

**Règle absolue** : si un écran ou un composant affiche plusieurs chaînes, elles sont toutes dans la même langue. Les mots `Done` / `In Progress` et `PROGRESSION GLOBALE` ne coexistent pas.

**Localisation** : on localise, on ne traduit pas mot à mot. "Get started" → "Commencer", pas "Obtenir commencé".

---

## Lexique terminologique (un concept = un mot)

Basé sur le vocabulaire officiel Claude Code + usage ulk.

| Concept | Terme retenu | À bannir / réserver |
|---------|-------------|---------------------|
| Les 95 définitions du catalogue | **agent** | subagent (sens différent) |
| Processus spawné via Task tool | **subagent** | agent (trop générique dans ce contexte) |
| Agent cloud Anthropic (`ulk ma`) | **managed agent** | — |
| Tâche dans le Kanban | **task** | item, ticket, card (pour l'UI) |
| Mise à jour incrémentale | **update** | upgrade (réservé au binaire) |
| Mise à niveau binaire | **upgrade** / **self-update** | — |
| Installation initiale | **install** | setup (pour CLI) |
| Sauvegarde | **save** (EN) / **enregistrer** (FR) | sauver, stocker |
| Supprimer | **delete** (EN) / **supprimer** (FR) | effacer, retirer, enlever |

---

## Voice chart

### Concept 1 — Précis

**Voice characteristics** : chiffré, direct, sans fioriture

**Description** : ulk ne parle pas pour ne rien dire. Chaque chaîne dit ce qui s'est passé, avec des faits. Le compte-rendu est actionnable, pas décoratif.

**Do**:
- `3 installed · 2 skipped · 1 failed` (status-board)
- `Already at v6.0.1 — up to date.`
- `agent "frodo" not found in ids.json (available: bruce, godspeed, 2b3)`

**Don't**:
- `Operation completed with some issues.`
- `Processing...` (sans feedback sur le résultat)
- `Quelque chose s'est mal passé.`

---

### Concept 2 — Expert-to-expert

**Voice characteristics** : confiant, sans sur-explication, respectueux du savoir de l'interlocuteur

**Description** : ulk parle à des développeurs qui savent ce qu'ils font. On donne l'information utile, pas le cours. On n'explique pas `go test ./...`, on le montre. Mais on ne cache pas les sorties de secours — l'expert fait des erreurs aussi.

**Do**:
- `ANTHROPIC_API_KEY is not set. Export it: export ANTHROPIC_API_KEY=sk-ant-...`
- `requires sudo — run manually: brew install ...`
- `Run ./install.sh --with-managed-agents first.`

**Don't**:
- `Une erreur s'est produite. Veuillez réessayer ultérieurement.` (vague, condescendant)
- `Authentification échouée (code 403)` (code système exposé)
- `Bienvenue dans ulk ! Pour commencer, veuillez...` (pédagogie non sollicitée)

---

### Concept 3 — Personnalité avec intention

**Voice characteristics** : chaleureux, identitaire, jamais décoratif

**Description** : les agents ont des noms pop culture, le footer a un Easter egg, les commits ont de la personnalité — parce que ça dit quelque chose sur qui fait cet outil. Mais chaque mot de personnalité a un job. La fantaisie gratuite qui ne sert pas l'utilisateur sort.

**Do**:
- `Bruce — Swedish Vallhund · guardian of the code` (footer, identité affirmée)
- `🧙 Gandalf signale une zone rouge depuis la dernière session.` (ton en accord avec le personnage)
- `Décompose avant d'agir.` (tagline Bruce, cohérent avec la posture)

**Don't**:
- Un Easter egg sur un message d'erreur critique (personnalité mal placée)
- Noms d'agents dans les messages d'erreur exposés à l'utilisateur final
- Emoji sur chaque ligne sans intention (`✅ ℹ️ ✓ →` mélangés = bruit)

---

### Concept 4 — Recovery-oriented

**Voice characteristics** : empathique sur les erreurs, toujours une sortie, jamais de cul-de-sac

**Description** : quand ça casse, l'utilisateur est déjà frustré. Le message ne le blâme pas, il nomme ce qui a échoué et propose ce qu'il peut faire ensuite. Chaque erreur = problème + sortie.

**Do**:
- `No task board found. Create a todo.md file to get started.`
- `No agents provisioned. Run: ulk ma provision`
- `Paiement refusé. Essayez un autre moyen de paiement.`

**Don't**:
- `No todo.md found — nothing to display.` (impasse)
- `(no agents provisioned)` (entre parenthèses, sans proposition)
- `Error.` (sans contexte, sans sortie)

---

## Tone par état émotionnel

| État | Tone | Exemple |
|------|------|---------|
| **Frustré** (erreur, blocage) | Empathique, orienté solution, sans blâme | `Install failed. Check your network and retry: ulk install` |
| **Confiant** (tâche routinière) | Efficace, minimal | `3 tasks done.` |
| **Prudent** (action irréversible) | Sérieux, transparent sur la conséquence | `Delete account? All data will be lost. This can't be undone.` |
| **Satisfait** (succès) | Positif, proportionné, bref | `✓ bruce — already provisioned (agent-abc123)` |
| **Perdu** (première utilisation) | Patient, étape par étape | `No task board found. Create a todo.md file to get started.` |

---

## Patterns obligatoires

### Boutons et actions
Pattern : `[Verbe] [objet]` · sentence case · pas de ponctuation

✅ `Browse agents` · `Install` · `Send request` · `Delete account`
❌ `Agent registry` · `OK` · `Submit` · `Cliquez ici`

### Messages d'erreur
Pattern : `[Ce qui a échoué]. [Cause si connue]. [Quoi faire].`

✅ `Agent "frodo" not found. Available: bruce, godspeed, 2b3.`
❌ `Error 404.` · `Une erreur s'est produite.` · `ANTHROPIC_API_KEY not set`

### Empty states
Pattern : `[Pourquoi c'est vide]. [Action pour peupler].`

✅ `No task board found. Create a todo.md file to get started.`
❌ `No todo.md found — nothing to display.` · `Aucune donnée.`

### Messages de succès
Passé, spécifique, minimal.

✅ `3 installed · 2 skipped · 1 failed` · `Already at v6.0.1 — up to date.`
❌ `Opération terminée avec succès !` · `C'est bon !`

### Emojis CLI
Règle : choisir un registre par surface et s'y tenir.

| Surface | Registre retenu |
|---------|-----------------|
| CLI Go stdout | Texte : `✓` succès · `✗` échec · `→` info · `⚠` warning |
| Agents (output FR) | Emoji OK : `✓` / `❌` / `ℹ️` / `⚠️` — mais un seul par ligne |
| Site | Pas d'emoji dans le corps de texte UI |

Règle spécifique `ulk ma` : choisir entre `✓`/`✗` (texte) ou `✅`/`❌` (emoji) — pas les deux sur le même écran.

---

## Règles de casse

| Contexte | Règle | Exemple |
|----------|-------|---------|
| Boutons, labels | Sentence case | `Browse agents` |
| Titres de section (site) | ALL CAPS (style éditorial ulk) | `THE PIPELINE` |
| Titres CLI (box TUI) | ALL CAPS | `OVERALL PROGRESS` |
| Noms d'agents | Lowercase | `bruce` · `godspeed` · `minitel` |
| Commandes CLI | Lowercase | `ulk install` · `ulk ma provision` |

---

## Changelog
- 2026-05-28 · minitel (67) · création du voice chart — politique bilingue + lexique Claude Code + 4 concepts + patterns obligatoires
