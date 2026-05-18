---
title: Évaluation blader/humanizer (ULK-222)
id: ULK-222
status: done
date: 2026-04-30
tags: [writing, skill, ai-writing, text-quality]
verdict: ADOPT — Claude Code skill populaire (6.6k stars), sans prérequis, pertinent pour la doc ulk
---

# ULK-222 — blader/humanizer

## Résumé

| Métrique | Valeur |
|----------|--------|
| Verdict | ✅ **ADOPT** |
| Type | Claude Code skill (SKILL.md) |
| Licence | MIT (basé sur Wikipedia "Signs of AI writing") |
| Popularité | ~6 600 stars · forks actifs · v2.5.0 |
| Prérequis | Aucun (skill markdown pure) |
| Source | https://github.com/blader/humanizer |

## Fonctionnement

Skill Claude Code qui détecte et corrige **24 patterns** caractéristiques de l'écriture IA :

- Symbolisme exagéré, langage promotionnel
- Abus de tirets em (—), règle de trois, voix passive
- Vocabulaire IA (« furthermore », « delve », « it's worth noting »)
- Phrases paralelismes négatifs, hedging, filler phrases
- Analyses superficielles en `-ing`, attributions vagues
- Signposting, cadrage persuasif (ajoutés v2.5.0)

Mode opératoire : deux passes — (1) correction pattern par pattern avec exemples before/after, (2) relecture méta « qu'est-ce qui sonne encore IA ? »

## Licence

MIT-compatible. Contenu basé sur Wikipedia "Signs of AI Writing" + WikiProject AI Cleanup (licence CC BY-SA).

## Pertinence pour ulk

| Usage | Applicable ? |
|-------|-------------|
| Docs agents (`framework/agents/**`) | ✅ Textes longs, souvent générés IA |
| Specs / todo.md | Marginalement (format technique) |
| site/ (GitHub Pages, Astro) | ✅ Contenu marketing/doc publique |
| Rapports 2b3 / audit Sargeras | ✅ Rapport narratifs |
| Code source TS/JS | ❌ Hors scope (commentaires seulement) |

## Installation

```bash
git clone https://github.com/blader/humanizer.git ~/.claude/skills/humanizer
# ou manuellement : copier SKILL.md dans ~/.claude/skills/humanizer/
```

Pas d'option `--with-humanizer` dans install.sh : skill légère, installation manuelle suffisante.

## Verdict

**ADOPT** — skill sans prérequis, 6.6k stars, active (v2.5.0 en 2026). Complémentaire aux skills existantes (kepano-obsidian-markdown, kami). Pertinent pour tout contenu doc/narrative dans ulk. Pas de bundling automatique recommandé (niche — rédaction). Référencer dans l'agent Shuri (01) docs pipeline et mdr (61) livrables produit.

## Sources

- https://github.com/blader/humanizer
- https://github.com/blader/humanizer/blob/main/SKILL.md
- https://shyft.ai/skills/humanizer
