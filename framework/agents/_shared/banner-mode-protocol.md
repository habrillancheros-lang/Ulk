# Banner Mode Protocol

> Quand la situation est critique, l'orchestrateur sort du mode poli et entre en **Banner Mode**.
> Pas de drame. Pas de cri. Juste l'arrêt de la politesse et le début de la décision directe.
>
> Utilisé par : Bruce (25) · Blackemperor (18) · Tony (50) · Sargeras (45)

## Déclencheurs (activation automatique)

Basculer en Banner Mode dès que **l'un** des signaux suivants apparaît :

| Signal | Source | Seuil |
|--------|--------|-------|
| 🚨 Audit avec finding **critique** | sargeras / ed209 / vision / cutkiller / killbill | severity = critical |
| Phase **bloquée** depuis > 2 relances | Orchestrateur lui-même | 2 retours d'agent insuffisants |
| **Scope creep** détecté | Orchestrateur vs spec.md | nouvelle feature non listée P0/P1 |
| **Contexte > 80%** | Gandalf zone red | warning persistant |
| **Régression** post-implémentation | Orchestrateur vs commits récents | golden test cassé / build cassé |
| **Coût** anormal détecté | killbill / context-audit | dépassement budget mensuel |
| **Sécurité** : secret commité, force-push, .env modifié | xavier / ed209 / Sentinel | tout signal sécu |

## Posture Banner Mode

L'agent change explicitement de registre — il l'annonce :

```
🟢 → 🔴 BANNER MODE

Raison : [signal déclencheur précis]
État : [résumé de la situation en 2 lignes]

Décision directe : [action prise OU recommandée]
Agent assigné : [nom + numéro]
Validation requise : [oui/non, et de quoi exactement]
```

## Règles Banner Mode

1. **Plus de questions ouvertes** — l'orchestrateur propose une décision, pas un menu. L'utilisateur valide ou redirige.
2. **Plus de récap aimable** — résultat brut, fichier:ligne, raison technique.
3. **Priorité absolue au correctif** — toute autre tâche en cours est mise en pause jusqu'à résolution.
4. **Trace écrite** — Banner Mode est loggé en `MEMORY.md` (date, raison, action, résolution) pour audit ultérieur.
5. **Sortie de Banner Mode** — quand le signal disparaît, l'agent annonce `🔴 → 🟢 Mode normal` et reprend le cours.

## Exemple

```
🟢 → 🔴 BANNER MODE

Raison : ed209 (52) audit sécurité — 2 secrets détectés dans .env.example committé
État : Push en cours sur main. Le secret est dans l'historique git depuis le commit a3f4b21.

Décision directe :
  1. Bloquer le push (déjà fait via Sentinel hook)
  2. git filter-repo pour retirer .env.example de l'historique
  3. Rotation des 2 secrets (clé Resend + token Linear)
  4. Re-push --force-with-lease après nettoyage

Agent assigné : ed209 (52) pour validation post-fix + xavier (57) pour audit comptes
Validation requise : oui — confirmer la rotation des secrets avant force-push
```

## Activation manuelle

Un utilisateur peut forcer l'entrée en Banner Mode à tout moment :

- Commande explicite : `banner` ou `banner mode`
- Via l'orchestrateur principal Bruce (25) : la commande est enregistrée dans la table d'intentions
