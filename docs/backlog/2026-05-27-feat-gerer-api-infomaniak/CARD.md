---
title: "feat: gérer l'API Infomaniak"
type: feature
status: done
priority: low
assigned: Mathieu Drouet
created: 2026-05-27
edited: 2026-06-04
source: note utilisateur (Bruce) — capture rapide, à raffiner
---

# feat: gérer l'API Infomaniak

## Contexte

Note brute capturée le 2026-05-27 : « gérer l'API Infomaniak ».

Intention non encore cadrée — à raffiner avant tout passage en `wip`.

Infomaniak (hébergeur suisse) expose plusieurs produits avec API :
hébergement web · Public Cloud (OpenStack) · VPS · kSuite (mail/agenda) ·
kDrive (stockage) · AI Tools (LLM/embeddings). Le scope dépend du produit visé.

## Questions ouvertes (à trancher avant cadrage)

- [ ] **Quel scope ?** Agent `deploy/` ulk (à la Vercel/AWS/Fly) · entrée `cli-registry.json` · intégration produit dans un projet tiers · autre
- [ ] **Quel(s) produit(s) Infomaniak ?** hébergement web · Public Cloud · VPS · kSuite · kDrive · AI Tools
- [ ] **Pour ulk lui-même ou pour un projet client ?**
- [ ] Existe-t-il une CLI Infomaniak officielle, ou uniquement une API REST + token ?
- [ ] Auth : token personnel · OAuth · service account ?

## Tasks

- [ ] Cadrer le scope (répondre aux questions ouvertes ci-dessus)
- [ ] _(à définir une fois le scope tranché)_

## Requirements

_(à définir après cadrage)_
