# Daily Update Check Protocol

> Vérification quotidienne, **propose-only**, des mises à jour disponibles :
> CLIs requises · skills (bundlées + externes) · binaire ulk.
> Pilote : **Bruce (25) Phase 0.6** — au premier démarrage de la journée.

## Principe

À la première invocation de Bruce dans une journée, vérifier si des mises à jour
sont disponibles et **les proposer** à l'utilisateur. Rien n'est jamais appliqué
sans confirmation explicite — appliquer une mise à jour est une action mutante.

Le travail de détection est fait en **pur shell** (`framework/tools/hooks/update-check.sh`,
installé dans `~/.claude/hooks/`), donc **0 token Claude**. Bruce lit le résumé
produit par le script et le présente.

## Gating — une fois par jour

Le script s'auto-limite à **1×/jour calendaire** via
`.claude/state/ulk-update-check.json` (`{"last_check_date": "YYYY-MM-DD"}`).
Bruce invoque le script à chaque démarrage ; le script ne refait le vrai travail
qu'une fois par jour et renvoie le résumé en cache le reste du temps.

## Ce qui est vérifié

| Cible | Commande de check | Commande d'application (proposée) |
|-------|-------------------|-----------------------------------|
| Binaire ulk | `ulk self-update --check` | `ulk self-update` |
| Agents + skills bundlées | `ulk update --check` | `ulk update` |
| Skills externes (registry) | `ulk skills update --dry-run` | `ulk skills update` |
| CLIs requises (présence) | probe `command -v` | `ulk install-deps --recommended` |

> **CLIs** : la vérification détecte les CLIs `required` **manquantes** (probe de
> présence). Les bumps de version par CLI relèvent de leur propre gestionnaire
> (brew / npm / cargo) — ulk signale l'absence et délègue l'install à `ulk install-deps`.

## Subcommands du script

```bash
~/.claude/hooks/update-check.sh tick     # (défaut) résumé du jour, gated 1×/jour
~/.claude/hooks/update-check.sh force    # relance immédiate (ignore le gate)
~/.claude/hooks/update-check.sh status   # date du dernier check + résumé en cache
~/.claude/hooks/update-check.sh reset    # efface le stamp → prochain tick re-vérifie
```

Variable : `ULK_UPDATE_CHECK_TIMEOUT` (défaut `12` s) — plafond des appels réseau.

## Garde-fous

- **Propose-only** — le script n'applique **jamais** une mise à jour.
- **Non-bloquant** — chaque check est best-effort (`|| true` + timeout). Hors-ligne
  ou `ulk` absent → la vérification est ignorée silencieusement, jamais d'erreur.
- **Silencieux quand tout est à jour** — Bruce ne présente le bloc que si au moins
  une mise à jour est disponible.

## Installation

**Activé par défaut** — `./install.sh` copie le script dans `~/.claude/hooks/`.
Opt-out : `./install.sh --without-update-check`.
Si le script n'est pas installé, Bruce dégrade en fallback inline best-effort
(`ulk self-update --check` + `ulk update --check`) sans gating persistant.
