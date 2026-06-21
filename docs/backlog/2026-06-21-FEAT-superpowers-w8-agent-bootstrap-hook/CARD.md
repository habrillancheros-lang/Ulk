---
title: W8 — Hook bootstrap auto-découverte agents (opt-in)
type: task
status: done
assigned: bruce
description: Hook SessionStart opt-in (--with-agent-bootstrap) qui injecte une mini-carte d'agents pertinents + la règle "vérifie un agent pertinent avant de répondre", inspiré de l'auto-injection using-superpowers. Léger pour respecter le budget contexte ulk.
created: 2026-06-21
edited: 2026-06-21
links:
  - "[[2026-06-21-milestone-superpowers-import]]"
priority: medium
effort: M
tags: [ulk, hooks, bootstrap, forcing-function, cli-go, opt-in]
---

# W8 — Hook bootstrap auto-découverte agents (opt-in)

**SUPERPOWERS-W8** · [P2] · Tier 3 · le plus invasif — opt-in obligatoire

Superpowers injecte `using-superpowers` au SessionStart (hook bash portable), forçant :
*« 1 % de chance qu'un skill s'applique → tu DOIS l'invoquer, avant toute réponse même une
question »*, avec table de Red Flags. ulk a des hooks SessionStart (xavier, handoff) mais
**aucun ne pousse à vérifier l'agent pertinent** — tout repose sur l'utilisateur qui tape
le bon nom (invocation 100 % manuelle).

## Pourquoi

Le forcing-function maximise la probabilité que le bon agent soit utilisé. Mais c'est
aussi le changement le plus invasif et le plus coûteux en contexte → **opt-in strict** et
**léger** (respecter le budget CLAUDE.md < 2 500 tokens et l'hygiène de contexte ulk).

## Quoi faire

### 1. Hook `--with-agent-bootstrap`

`framework/cli/internal/config/hooks.go` (+ template hook) — SessionStart opt-in qui
injecte, en `additionalContext` (0 token Claude côté génération) :

- une **mini-carte** « pour cette tâche, considère : bruce / robocop / shuri / tony… »
  (bornée aux pivots, comme `## Agent System` de CLAUDE.md) ;
- la **règle** : « avant de répondre, vérifie s'il existe un agent/skill pertinent ; s'il y
  a même 1 % de chance, considère-le » ;
- une **table de Red Flags** courte (rationalisations : « c'est juste une question »,
  « j'explore d'abord »…).

### 2. Garde-fous contexte

- Contenu minimal (pas le catalogue complet — renvoyer à `registry.md`).
- Respecter `context-hygiene-protocol.md` et la Règle 5 (lock the prefix : ne pas alourdir
  le préfixe de cache).
- Mesurer le surcoût d'injection et le documenter.

### 3. Documentation install

Ajouter `--with-agent-bootstrap` à `.claude/rules/install-reference.md` + une ligne dans
`CLAUDE.md` § Path-Specific Rules ou Native Features.

## Fichiers concernés

| Fichier | Action |
|---|---|
| `framework/cli/internal/config/hooks.go` | **Ajouter** hook opt-in |
| `framework/cli/...` (templates hooks) | Script SessionStart d'injection |
| `.claude/rules/install-reference.md` | Documenter `--with-agent-bootstrap` |
| `CLAUDE.md` | Mention du flag (si budget OK) |

## Critères de done

- [x] Flag `--with-agent-bootstrap` (off par défaut) — catalog.go HookModule + install.go (3 points + struct)
- [x] Hook injecte mini-carte pivots + règle de vérification + Red Flags (agent-bootstrap.sh)
- [x] Contenu borné (renvoi vers registry.md, ~12 lignes, no-op hors repo git)
- [x] Respect hygiène contexte (Règle 5 documentée dans la fixture + install-reference : ne pas toggle mid-projet)
- [x] `cd framework/cli && go test ./...` vert (+ test flag-list + pedagogy bounds ajustés)
- [x] Documenté dans `install-reference.md` (CLAUDE.md non touché — budget préservé)

## Risque

Le plus susceptible d'alourdir le contexte / casser le cache. À garder strictement opt-in
et à valider avec un eval comportemental (W7) avant promotion éventuelle en défaut.
