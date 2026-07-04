---
title: "AIDD V4 — Champ outcome: sur les cartes spec faru + checkpoint obiwan en Phase Ship"
type: feat
status: todo
created: 2026-07-04
edited: 2026-07-04
description: "Gap #5 audit AIDD — la pensée outcome existe (obiwan) mais n'est pas câblée dans la boucle de livraison."
priority: P2
effort: M
tags: [ulk, aidd, product]
---

# AIDD V4 — Champ `outcome:` sur les cartes spec faru + checkpoint obiwan en Phase Ship

## Contexte

Carte fille de l'audit `docs/audits/aidd-alignment-2026-07-04.md` (issue #232), gap #5 (Qualité).

**V4 Outcome over Output 🟠** — obiwan (61) porte la roadmap par outcomes
(`61-obiwan.md:254`) et picsou (56) les coûts, mais rien ne relie un incrément shippé à un
résultat business : la seule métrique automatique du pipeline est la **vélocité** de
task-runner (`04-task-runner.md:753-759`) — une métrique d'output, précisément le travers
que la valeur dénonce.

## Tâches

- [ ] Ajouter un champ `outcome:` (métrique de succès business + comment la lire) au template de carte **spec** faru (`_shared/faru-protocol.md`) — optionnel sur task/fix/chore
- [ ] Ajouter un checkpoint obiwan **optionnel** en Phase Ship de bruce (`25-bruce.md`) : « cet incrément sert quel outcome ? » avant release
- [ ] Garde-fou vanity metrics : une ligne dans `_shared/base-rules.md` ou le protocole faru
- [ ] Mettre à jour la doc (faru-protocol, agents-authoring si le frontmatter carte est spécifié)

## Definition of Done

- Une carte spec créée par shuri porte un `outcome:` inspectable
- bruce Phase Ship propose le checkpoint obiwan quand `outcome:` est présent
- Audit AIDD V4 repasserait 🟢
