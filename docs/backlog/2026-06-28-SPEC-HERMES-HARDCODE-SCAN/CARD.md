---
title: "hardcode-scan — adaptation de hardcode"
type: spec
status: todo
issue: 247
assigned: Mathieu Drouet
description: Skill Hermes qui scanne un dépôt pour détecter et corriger les données hardcodées (secrets, URLs env-spécifiques, magic values).
created: 2026-06-28
edited: 2026-06-28
links:
  - docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md
  - docs/research/transposition-ulk-hermes-2026-06-28.md
priority: low
effort: S
tags: [hermes, ulk, transposition, skill, scan, secrets, hardcode]
---

# hardcode-scan — adaptation de hardcode

**Épic** : [Adaptation ULK → Hermes](docs/backlog/2026-06-28-MILESTONE-HERMES-ADAPTATION/CARD.md) · **Priorité** : P3
**Source ULK** : `hardcode` · **Cible Hermes** : skill `hardcode-scan` (`skills/software-development/hardcode-scan/SKILL.md`)

L'agent `hardcode` dans ULK scanne le code source pour trouver les credentials, URLs/IPs env-dépendantes et magic values, puis propose des corrections (variables d'env, constantes nommées). La transposition Hermes est quasi directe : même logique de scan, même catégories, même output. Hermes l'exécutera sur les dépôts référencés dans le vault ou via le skill `github`.

## Ce qui se transpose proprement
- Catégories de détection : secrets/tokens, IPs/URLs hardcodées, magic numbers
- Format de rapport `fichier:ligne : type : valeur masquée`
- Suggestions de remplacement (variable d'env ou constante)

## Adaptation Hermes
Esquisse du `SKILL.md` :
```yaml
---
name: hardcode-scan
description: "Scanne un dépôt pour détecter secrets, URLs env-spécifiques et magic values hardcodées. Rapport fichier:ligne avec suggestions."
version: 1.0.0
platforms: [linux, macos]
metadata:
  hermes:
    tags: [scan, secrets, security, hardcode, env]
    related_skills: [github, cost-audit]
---
```
- **delegate_task** : possible si le dépôt est volumineux (déléguer le scan par répertoire)
- **cron** : non — déclenchement à la demande ou post-commit via skill `github`
- **Vault** : écriture optionnelle du rapport dans `Resources/reports/hardcode-YYYY-MM-DD.md`
- **Modèle conseillé** : haiku — pattern matching, pas de raisonnement lourd

## Étapes
1. Copier les patterns de détection ULK (`hardcode`) dans le `SKILL.md`
2. Adapter la cible : dépôt local ou cloné via skill `github`
3. Paramètre `--fix` optionnel : propose un diff, attend confirmation
4. Écrire le rapport et le stocker dans le vault si demandé
5. Tester sur un dépôt de démo avec au moins une clé API fictive et une URL hardcodée

## Critères d'acceptation
- [ ] Détecte a minima : tokens/keys, IPs, URLs http://localhost ou 192.168.x.x, nombres magiques non commentés
- [ ] Mode `--report-only` sans modification (défaut)
- [ ] Rapport lisible Markdown dans vault ou stdout

## Pièges
- Faux positifs sur les URLs de documentation (exclure `example.com`, `localhost` dans les tests)
- Ne pas proposer de fix automatique sans `--fix` explicite — Hermes ne doit pas modifier le code sans accord
