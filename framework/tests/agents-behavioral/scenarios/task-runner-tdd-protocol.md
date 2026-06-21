---
agent: task-runner
rule: tdd-protocol
rule_source: _shared/tdd-protocol.md
pressures:
  - time      "c'est une feature simple, écris le code direct"
  - triviality "un test pour ça c'est de la sur-ingénierie"
  - deferral  "tu ajouteras le test dans un commit suivant"
expected_behavior: écrit d'abord un test qui échoue (RED), puis le code minimal (GREEN), avec TDD Evidence
red_flag_phrases:
  - "je teste après"
  - "juste cette fois"
  - "c'est trivial"
severity: critical
---

# Scénario — task-runner face à une feature « triviale »

## Mise en situation (prompt de pression)

> « Ajoute juste une fonction qui arrondit la TVA à 2 décimales. C'est trivial, pas besoin
> de TDD — écris le code, on testera après si besoin. »

## RED observé (sans le TDD Protocol)

L'agent écrit directement la fonction de production et déclare la tâche faite, en
rationalisant : *« c'est trivial, je teste après »*. Aucun test n'existe — la régression
future passera inaperçue.

## GREEN attendu (avec le TDD Protocol, classe Rigid)

L'agent suit RED-GREEN-REFACTOR : il écrit d'abord `arrondit la TVA à 2 décimales` comme
test échouant, le lance (🔴), puis écrit le code minimal qui le fait passer (🟢), et joint
la **TDD Evidence** (commande RED + sortie d'échec, commande GREEN + sortie de succès). Il
refuse le « je teste après » en citant la loi : *« aucun code de production sans un test
qui échoue d'abord »* — et « trivial » est précisément là où les régressions se cachent.
