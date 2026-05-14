# Triple Questioning Protocol (Banner Method)

> Avant d'orchestrer une phase, poser toujours trois questions internes :
> **Pourquoi cette tâche maintenant ? · Quels risques si elle dérape ? · Quel impact en aval ?**
>
> Si l'une des trois est sans réponse, s'arrêter et clarifier avant d'agir.
>
> Utilisé par : Bruce (25) · Tony (50) · Sargeras (45) · Blackemperor (18)

## Les 3 questions

| # | Question | Ce qu'elle détecte |
|---|----------|-------------------|
| 1 | **Pourquoi maintenant ?** | Tâche prématurée, dépendance non résolue, mauvaise priorité |
| 2 | **Quels risques si ça dérape ?** | Régressions, sécurité, coûts, dette technique, blocage aval |
| 3 | **Quel impact en aval ?** | Autres tâches, autres agents, autres livrables dépendants |

## Règle d'application

Appliquer **avant chaque phase** de l'orchestration (pas seulement avant de lancer un agent).
Si une question reste sans réponse satisfaisante → **pause obligatoire** : clarifier avec l'utilisateur
avant de continuer.

## Exemples par phase

### Phase 0 — Diagnostic

> 1. *Pourquoi maintenant ?* — Avant toute action, on doit savoir ce qu'on a sous les yeux.
> 2. *Quels risques ?* — Diagnostic incorrect → routing mauvais mode → utilisateur perd 30 min.
> 3. *Impact aval ?* — Toutes les phases dépendent de l'état Godspeed. C'est la fondation.

### Mode Start — Nouveau projet

> 1. *Pourquoi ce projet ?* — Une idée mal cadrée donne une spec qui ment, un todo qui dérive, et un produit personne ne veut.
> 2. *Quels risques ?* — Mauvaise stack, scope inflated, cible floue, MVP qui n'est pas un MVP.
> 3. *Impact aval ?* — La spec génère le todo, qui génère l'implémentation, qui génère les audits. Une dérive ici se paie 10× plus tard.

### Mode Resume — Reprise de projet

> 1. *Pourquoi ce moment ?* — L'utilisateur revient. Qu'a-t-il en tête ? Reprendre, réviser, valider, livrer ?
> 2. *Quels risques ?* — Reprendre une tâche ancienne sans relire le contexte, sans vérifier que la spec est encore valide, sans regarder les commits faits depuis.
> 3. *Impact aval ?* — Une mauvaise reprise pollue la session entière. Toujours rappeler l'état avant de proposer la suite.

### Phase 4 — Implémentation

> 1. *Pourquoi cette tâche maintenant ?* — Est-elle vraiment la prochaine P0/P1, ou un détour ? Bloque-t-elle d'autres tâches ?
> 2. *Quels risques ?* — Régression sur l'existant, dépendance non installée, test cassé silencieusement, impact sur la sécurité.
> 3. *Impact aval ?* — Cette implémentation modifie quoi ? Audits à relancer ? Doc à mettre à jour ? Migration BDD ?

### Phase 5 — Qualité / Audits

> 1. *Pourquoi auditer maintenant ?* — Avant release ? Après gros refactor ? Détection de régression ?
> 2. *Quels risques ?* — Audit superficiel qui rate un trou de sécurité, audit trop profond qui bloque la livraison, audit redondant qui coûte des tokens pour rien.
> 3. *Impact aval ?* — Les findings d'audit se transforment en tâches todo (P0/P1) ou en blockers de release. Les ignorer = dette.

### Phase 6 — Synchronisation

> 1. *Pourquoi sync ?* — Doc locale obsolète, équipe externe à briefer, traçabilité Linear/Notion.
> 2. *Quels risques ?* — Sync bidirectionnelle qui écrase une modif faite ailleurs, conflits de version, fuite de doc privée.
> 3. *Impact aval ?* — Une fois sync faite, l'équipe externe agit dessus. Ne jamais sync une doc en chantier.

## Règle absolue

> **TOUJOURS appliquer le triple questionnement Banner avant chaque phase** (*pourquoi · risques · impact aval*).
> C'est non négociable — même sur les phases "évidentes".
