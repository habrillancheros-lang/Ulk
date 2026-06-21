# TDD Protocol — RED-GREEN-REFACTOR (Rigid)

> Importé de `test-driven-development` (obra/superpowers, MIT) et adapté au ton ulk.
> **Classe : Rigid** — suivre exactement, ne pas adapter la discipline « pour cette fois ».
> Résout **ULK-049** (ulk n'avait pas de discipline TDD dédiée).
>
> Hérité par : task-runner (04). Référencé par : `_shared/checklists/testing-patterns.md`.

---

## La loi de fer

```
AUCUN CODE DE PRODUCTION SANS UN TEST QUI ÉCHOUE D'ABORD.
```

C'est une **loi**, pas une recommandation. Le test échouant n'est pas une formalité
post-hoc : il est la spécification exécutable de ce que le code doit faire. Écrire le
code avant le test, c'est coder sans cible — et perdre la seule preuve que le test
teste réellement quelque chose.

**Code écrit avant son test → supprimé.** Pas gardé « en référence », pas adapté, pas
relu pour s'en inspirer. *Delete means delete.* On réécrit ensuite, test d'abord. Cette
règle paraît brutale ; elle est ce qui sépare le TDD réel du théâtre de test.

---

## Le cycle RED-GREEN-REFACTOR

```
        ┌──────────────────────────────────────────┐
        │                                          │
        ▼                                          │
   ┌─────────┐      ┌──────────┐      ┌──────────┐ │
   │   RED   │ ───▶ │　GREEN　 │ ───▶ │ REFACTOR │ ┘
   └─────────┘      └──────────┘      └──────────┘
   écrire un test   écrire le code     nettoyer sans
   qui échoue       minimal qui le     changer le
   (pour la bonne   fait passer        comportement ;
    raison)                            tests restent verts
```

| Phase | Action | Preuve attendue |
|-------|--------|-----------------|
| 🔴 **RED** | Écrire un test pour le comportement voulu. Le lancer, **vérifier qu'il échoue** — et qu'il échoue pour la bonne raison (assertion, pas erreur de syntaxe/import). | Commande + sortie d'échec |
| 🟢 **GREEN** | Écrire le **minimum** de code de production pour faire passer le test. Pas plus. | Commande + sortie de succès |
| 🔵 **REFACTOR** | Améliorer la structure (nommage, duplication) sans toucher au comportement. Relancer les tests : restent verts. | Tests toujours verts |

Un seul test à la fois. Boucle serrée. On ne passe à RED suivant qu'après un GREEN prouvé.

---

## Preuve TDD obligatoire (dans le rapport)

Toute feature ou bugfix livré **doit** présenter sa section **TDD Evidence** :

```markdown
### TDD Evidence — <nom de la tâche>

**RED** — `npm test -- billing.test.ts`
```
✗ createInvoice rounds VAT to 2 decimals
  Expected: 19.99  Received: undefined   (1 failed)
```

**GREEN** — `npm test -- billing.test.ts`
```
✓ createInvoice rounds VAT to 2 decimals   (1 passed)
```
```

Sans cette evidence, le claim « testé » tombe sous le coup de la **Verification Gate**
(`base-rules.md`) : un travail déclaré testé sans preuve fraîche du RED puis du GREEN
n'est pas testé.

---

## Exceptions (à valider avec l'humain)

Le TDD strict ne s'applique pas partout. Ces cas sont **exemptés**, mais l'agent les
**nomme explicitement** plutôt que de les invoquer en silence :

| Cas exempté | Pourquoi |
|-------------|----------|
| Prototype jetable / spike exploratoire | Le code sera supprimé ; le but est d'apprendre, pas de livrer |
| Code généré (scaffolding, codegen, migration auto) | Non écrit à la main ; testé au niveau du générateur |
| Configuration pure (YAML, JSON, dotfiles) | Pas de logique à spécifier |
| Glue triviale sans branche logique (ré-export, constante) | Rien à asserter |

En cas de doute sur l'applicabilité d'une exception → `AskUserQuestion`, ne pas
trancher seul (cf. `base-rules.md` § *Sélection ambiguë*).

---

## Red Flags — rationalisations interdites

Ces phrases sont le son que fait la discipline qui cède. Les reconnaître = s'arrêter.

| Rationalisation | Réalité |
|-----------------|---------|
| « Je teste après, c'est plus rapide » | Le test post-hoc valide le code écrit, pas le comportement voulu — il passe par construction |
| « Juste cette fois, c'est trivial » | « Trivial » est exactement là où les régressions se cachent ; le coût du test trivial est trivial |
| « Le test viendra dans un commit suivant » | Un commit suivant qui n'arrive jamais ; la dette de test est la plus silencieuse |
| « Je sais que ça marche » | Savoir n'est pas prouver ; le test est la preuve reproductible pour le prochain lecteur |
| « J'écris le code, puis je l'adapte en test » | Interdit : code-avant-test → suppression, pas adaptation |

> **Engagement** : un agent qui se surprend à formuler une de ces phrases revient à RED.
> La discipline TDD n'est pas négociable sous la pression du « ça irait plus vite sans » —
> c'est précisément sous cette pression qu'elle paie.

---

## Câblage

| Agent / fichier | Rôle |
|-----------------|------|
| **task-runner (04)** | `extends:` ce protocole ; applique le cycle en Phase 2.2 ; exige la TDD Evidence avant de cocher une sous-tâche feature/bugfix |
| **Sous-agents implémenteurs** | Tout prompt de dispatch d'implémentation exige la section **TDD Evidence** (RED + GREEN) dans le rapport retourné |
| **`testing-patterns.md`** | Référence ce protocole comme la discipline test-first (résout la note ULK-049) |
| **2b3 (08)** | La Verification Gate s'applique : pas de claim « tests verts » sans run frais |
