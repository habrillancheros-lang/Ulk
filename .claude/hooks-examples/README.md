# Hooks Examples

> Recettes de hooks Claude Code prêtes à copier dans `~/.claude/settings.json`.
> Ces fichiers ne sont **jamais activés automatiquement** — c'est intentionnel.

## Pourquoi des exemples et pas des hooks installés ?

Les hooks modifient le comportement de Claude Code à chaque session. Les installer
silencieusement serait intrusif. À la place, ulk fournit des recettes que tu copies
manuellement après les avoir lues.

## Hooks disponibles

| Fichier | Sujet | Quand l'utiliser |
|---|---|---|
| `memory-loop.json` | Boucle de mémoire automatique (vault Obsidian) | Tu utilises lovecraft (47) et tu veux que la capture/distribution se fasse automatiquement en début/fin de session |

## Installation

### Méthode 1 : copie via install.sh

```bash
./install.sh --with-memory-loop
```

Cette commande copie `memory-loop.json` dans `~/.claude/hooks-examples/` (si tu n'es
pas en mode symlink). **Elle ne touche PAS à `~/.claude/settings.json`** — c'est à toi
de fusionner le bloc `hooks` dans tes settings.

### Méthode 2 : copie manuelle

1. Lire `memory-loop.json`
2. Comprendre ce que fait chaque hook (lis le `_comment`)
3. Copier le bloc `hooks` (sans le `_comment` ni `_install`) dans `~/.claude/settings.json`
4. Si tu as déjà un bloc `hooks`, fusionner les arrays par event (`SessionStart`, `Stop`, `PostToolUse`)

Exemple de fusion :

```json
{
  "hooks": {
    "SessionStart": [
      { "matcher": "*", "hooks": [ /* ton hook existant */ ] },
      { "matcher": "*", "hooks": [ /* hook ulk memory-loop */ ] }
    ]
  }
}
```

## Désactiver

Supprimer le bloc correspondant de `~/.claude/settings.json`. Aucun nettoyage ulk requis.

## Référence

Voir `agents/_shared/memory-protocol.md` pour la spécification complète de la boucle de mémoire.
