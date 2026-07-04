# Routine — sync-issues (quotidienne)

> Type : **Schedule** · Cadence : quotidienne (~06h17 heure locale) · Agent porteur : `routine (53)`
> Moteur : `framework/tools/sync-issues.sh` · Skill : `/sync-issues`

Garde l'invariant **carte Faru `todo`/`wip` ↔ issue GH ouverte** sans supervision.
Tourne sur un checkout cloud frais (pas dans le working tree local → aucune collision
avec les sessions concurrentes).

---

## Prompt auto-suffisant (à coller dans la routine cloud)

```
Tu es la routine « sync-issues » du projet ulk (repo izo/Ulk).

OBJECTIF : réconcilier les cartes du backlog Faru avec les issues GitHub, dans les deux sens.

PÉRIMÈTRE :
- Repo : izo/Ulk, branche source : main
- Branche de travail : claude/sync-issues-$(date +%Y-%m-%d)
- Fichiers : docs/backlog/**/CARD.md · issues GitHub ouvertes

ÉTAPES :
1. Vérifier que `gh auth status` répond et que `docs/backlog/` existe. Sinon : écrire
   « Rien à faire — prérequis absents » dans docs/routines/sync-issues-log.md et terminer.
2. Lancer un DRY-RUN : `framework/tools/sync-issues.sh`. Lire le bilan.
3. Si le bilan est 0/0/0 (rien à créer) : écrire « Rien à faire — backlog aligné (YYYY-MM-DD) »
   dans docs/routines/sync-issues-log.md et terminer SANS créer de branche ni de PR.
4. Sinon, APPLIQUER : `framework/tools/sync-issues.sh --apply`.
5. Committer UNIQUEMENT les changements sous docs/backlog/ (nouvelles cartes + frontmatter
   `issue:` ajouté). Ne JAMAIS committer d'autres fichiers modifiés (sessions concurrentes).
   git checkout -b claude/sync-issues-$(date +%Y-%m-%d)
   git add docs/backlog
   git commit -m "chore(backlog): sync cartes ↔ issues GH ($(date +%Y-%m-%d))"
6. Pousser la branche et ouvrir une PR titrée « chore: sync backlog ↔ issues (YYYY-MM-DD) »
   listant dans le corps : N issues créées, M cartes créées.
7. Ajouter une ligne au journal docs/routines/sync-issues-log.md :
   « YYYY-MM-DD · +N issues · +M cartes · PR #X ».

SUCCÈS = le script sort en code 0 ET (aucune divergence) OU (une PR reviewable contient
les nouvelles cartes/liens).

LIMITES — NE PAS :
- fermer, éditer le statut ou triager des issues existantes ;
- committer hors de docs/backlog/ ;
- pousser sur main directement (toujours passer par une PR claude/) ;
- créer une carte pour une issue de bot ou labellisée dependencies/wontfix/duplicate/invalid/
  question (déjà filtré par le script — ne pas contourner).

EN CAS D'ERREUR : ne pas committer partiellement. Ouvrir une issue « sync-issues: échec
routine YYYY-MM-DD » avec le stderr, puis terminer.
```

---

## Routine enregistrée

- ID : `trig_01Emh1Mpd8tG7ZLaVhKTNeMz` · gestion : https://claude.ai/code/routines/trig_01Emh1Mpd8tG7ZLaVhKTNeMz
- Environnement : Default (`env_011CUJzFcq55f3EDuopxXAnW`) · modèle : `claude-sonnet-5`
- État initial : **`enabled: false`** — activer une fois `sync-issues.sh` mergé sur `main`.

## Cron

- Expression enregistrée : `17 4 * * *` **UTC** = 06h17 Paris (CEST) / 05h17 (CET hiver)
- Trigger : Schedule (min. 1 h d'intervalle côté cloud)
- 7 j de TTL si créée via `CronCreate` (session) → pour une routine **permanente**, la créer
  côté cloud via la skill `/schedule` ou `claude.ai/routines`.

## Prérequis de fonctionnement

- `framework/tools/sync-issues.sh` **présent sur `main`** (la routine checkout main).
- Accès `gh` au repo depuis l'environnement cloud (GitHub App Claude Code installée sur izo/Ulk).

## Journal

Voir `docs/routines/sync-issues-log.md` (créé au premier run).
