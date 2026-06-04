# Handoff Protocol — Session Continuity

> Référence : `framework/community-skills/handoff/SKILL.md`
> Spec : `docs/backlog/2026-05-20-FEATURE-ULK-HANDOFF/CARD.md`

## Rôle

`/ulk:handoff` produit un snapshot d'état pour la session suivante. Il comble le chaînon manquant entre 2b3 (checkpoint git) et lovecraft (mémoire long-terme).

## Fichier produit

`docs/_handoff/HANDOFF.md` — fichier unique, écrasé à chaque handoff. Pas d'historique.

Gitignored par défaut (`docs/_handoff/`). Opt-in commit : `git add -f docs/_handoff/HANDOFF.md`.

## Scope — distinctions critiques

| Fichier | Scope | Durée | Format |
|---------|-------|-------|--------|
| `HANDOFF.md` | Session → session immédiate | ≤ 7 jours | Snapshot état mental |
| `MEMORY.md` | Patterns durables projet | Permanent | Faits + décisions |
| `docs/_memory/**` | Mémoire long-terme classée | Permanent | Markdown + frontmatter |
| `CLAUDE.md` | Règles & configuration | Stable | Doc projet |

Règle de routage : *« utile dans 6 mois ? »* → MEMORY.md/lovecraft. *« utile pour reprendre demain ? »* → HANDOFF.md/handoff.

## Intégration agents

### godspeed (00) — Phase 0.5

Avant le scan principal, godspeed vérifie si `docs/_handoff/HANDOFF.md` existe et date de moins de 7 jours. Si oui, il l'inclut dans le rapport sous la clé `handoff:` pour que Bruce puisse l'exposer à l'utilisateur.

```bash
HANDOFF="docs/_handoff/HANDOFF.md"
if [ -f "$HANDOFF" ]; then
  AGE_DAYS=$(( ( $(date +%s) - $(stat -f %m "$HANDOFF" 2>/dev/null || stat -c %Y "$HANDOFF") ) / 86400 ))
  [ "$AGE_DAYS" -lt 7 ] && echo "handoff:yes age:${AGE_DAYS}d" || echo "handoff:stale age:${AGE_DAYS}d"
else
  echo "handoff:no"
fi
```

### 2b3 (08) — Phase 5.9

Après la Phase 5.8 (Memory Capture), 2b3 génère automatiquement HANDOFF.md. Phase non-bloquante.

## Hook opt-in (`--with-handoff-hook`)

```
./install.sh --with-handoff-hook
```

Installe deux hooks bash dans `~/.claude/settings.json` :

- **Stop** : si `HANDOFF.md` absent ou modifié il y a > 30 min, affiche un rappel non-bloquant
- **SessionStart** : si `HANDOFF.md` existe et < 7 jours, affiche son contenu en début de session

Les hooks sont purement bash (0 tokens Claude). La génération LLM nécessite `/ulk:handoff`.

## Modes

| Commande | Usage |
|---------|-------|
| `/ulk:handoff` | Génère le HANDOFF.md complet |
| `/ulk:handoff --quick` | Résumé 5 lignes (pas de fichier) |
| `/ulk:handoff --read` | Affiche HANDOFF.md existant |
