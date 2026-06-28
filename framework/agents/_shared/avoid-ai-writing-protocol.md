# Protocole Avoid-AI-Writing

> Référence : `conorbronsdon/avoid-ai-writing` (MIT) · Skill v3.7.2 · 46 catégories · 3 modes · 6 profils contexte.
> Détecteur déterministe : npm `avoid-ai-writing-detector` · 0 token Claude · score 0–100.

## Objectif

Éradiquer les **AI-tells** des sorties prose ulk : patterns lexicaux, structurels et stylistiques qui signalent immédiatement une origine LLM à un lecteur humain. Applicable à : rapports d'audit, specs, release notes, microcopy, copy marketing, docs API, comptes-rendus de session.

## Modes disponibles

| Mode | Déclencheur | Usage ulk |
|------|------------|-----------|
| `detect` | `avoid-ai-writing detect` | Scan rapide, listing des violations — gate non-bloquant 2b3 |
| `rewrite` | `avoid-ai-writing` (défaut) | Réécriture complète — agents de production de prose finale |
| `edit` | `avoid-ai-writing edit` | Correction in-place — quand le draft existe déjà |

## Profils contexte

| Profil | Quand l'utiliser | Agents ulk |
|--------|-----------------|-----------|
| `docs` | Specs, CLAUDE.md, README, API docs | shuri (01), happy (49), verify (65) |
| `technical-blog` | Rapports d'audit, comptes-rendus | sargeras (45), ed209 (52), frodo (62), 2b3 (08), vision (05) |
| `blog` | Copy marketing, release notes, onboarding | brigitte (24), minitel (67), marketing-maestro |
| `linkedin` | Posts produit, announcements externes | brigitte (24) mode=post |
| `casual` | Réponses support, issue comments | jean-claude (76) |
| `investor-email` | Pitch, fundraising copy | — (hors scope ulk) |

> **Règle** : profil `technical-blog` par défaut sur tous les rapports — il supprime les flags légitimes ("robust", "ecosystem", "seamless" en contexte technique). Profil `docs` sur la documentation structurée.

## Catalogue des tells — P0 (bloquants)

Ces patterns **tuent la crédibilité**. Bannir sans exception :

| Pattern | Exemples verbatim | Pourquoi |
|---------|-------------------|----------|
| Sycophantie | "Excellente question !", "Certainement !", "Je serais ravi…", "Absolument !" | Inhérent aux chatbots, pas à un outil |
| Mystification | "Delve into", "Embark on", "Leverage synergies", "Foster innovation" | Vocabulaire PR vide |
| Inflation de signification | "It's not just X, it's Y", "Not only X but also Y, Z, and beyond" | Structure rhétorique LLM |
| Conclusions creuses | "In conclusion, X is important", "As we move forward", "The future of X" | Remplissage |
| Opening pompeux | "In today's rapidly evolving landscape", "In an era of unprecedented…" | Cliché d'intro LLM |
| Acknowledgment loop | "Great point!", "That's a fascinating perspective", "I understand your concern" | Miroir chatbot |

## Catalogue des tells — P1 (odorants)

Flaggés en cluster (≥2 dans un même paragraphe) :

- Em-dash abusif (`—`) comme substitut de la ponctuation normale
- Énumérations triadiques toujours en 3 points ("First… Second… Finally…")
- `Robust`, `Comprehensive`, `Innovative`, `Cutting-edge` sans preuve concrète
- Phrases en `-ing` nominalisées ("leveraging", "enabling", "fostering")
- "It's worth noting that…" / "It should be mentioned that…"
- Transitions scolaires : "Furthermore", "Moreover", "Additionally", "However,"
- Questions rhétoriques suicidaires : "But what does this mean for X?"

## Catalogue des tells — P2 (polish)

- Headers en Title Case excessif sur tout le document
- Répétition du sujet en début de section après avoir nommé l'agent
- Parenthèses d'explication évidente : "(i.e., …)", "(which means…)"
- Faux subjectif : "I believe", "I think", "In my view" — outil ≠ opinion

## Intégration : agents producteurs de prose

Tout agent déclarant `loads_skills: …, avoid-ai-writing` doit, **avant de retourner son output final** :

```
/avoid-ai-writing detect [draft]
```

Si score > 40 (profil `technical-blog`) ou > 25 (profil `blog`/`docs`) :
- **P0 trouvés** → corriger avant de retourner l'output
- **P1/P2 seulement** → corriger si possible, sinon signaler dans le output

Ne pas invoquer le skill sur :
- Les extraits de code (fenced blocks)
- Les citations textuelles
- Les tableaux de données
- Les templates YAML/JSON

## Intégration : gate 0-token (2b3, detect)

Le détecteur npm `avoid-ai-writing-detector` (`node ≥18`, pas de build) permet un scan **sans token Claude** :

```bash
# Installation (une fois, via cli-registry)
npm install -g avoid-ai-writing-detector

# Pattern de scan dans 2b3 ou CI
AI_DETECT=$(node -e "
  const AI = require('avoid-ai-writing-detector');
  const text = require('fs').readFileSync(process.argv[1], 'utf8');
  const r = AI.analyzeText(text, {contextMode: 'technical'});
  console.log(r.score + ' ' + r.label + ' (' + r.issues.length + ' issues)');
" "$MDFILE" 2>/dev/null || echo "skip")
```

### Seuils pour gate 2b3 (non-bloquant, rapport seul)

| Score | Label | Action |
|-------|-------|--------|
| 0–20 | Minimal | ✅ Silencieux |
| 21–40 | Some | `ℹ️` mention dans rapport |
| 41–70 | Strong | `⚠️` avertissement + liste des 3 pires issues |
| 71–100 | Heavy | `🔴` alerte + bloquer jusqu'à correction (interactif seulement) |

> Le gate est **non-bloquant en mode non-interactif** (cron, CI). En mode interactif, Heavy déclenche une pause.

## Frontmatter agent — convention

```yaml
loads_skills: …, avoid-ai-writing
extends:
  - _shared/avoid-ai-writing-protocol.md  # si l'agent est un producteur de prose primaire
```

## Coexistence avec les skills existantes

| Skill | Relation |
|-------|----------|
| `ux-writing` | Complémentaire — ux-writing dicte la voix (Purposeful/Concise/Conversational/Clear), avoid-ai-writing élimine les tells LLM |
| `brand-guidelines` | Complémentaire — brand-guidelines définit le ton de marque, avoid-ai-writing nettoie le signal parasite |
| `internal-comms` | Complementaire — appliquer avoid-ai-writing en mode `blog` avant de finaliser |
| `hallmark` | Complémentaire — hallmark audit l'UI, avoid-ai-writing audit la prose des labels/messages |

## Installation

```bash
# Via ulk skills update (après ajout dans skills-sources.json)
ulk skills update

# Via npx direct
npx skills add conorbronsdon/avoid-ai-writing

# Détecteur npm
npm install -g avoid-ai-writing-detector
```

## Changelog

- `2026-06-28` · bruce (25) · Intégration initiale ulk — 6 couches (L1-L6), 28 agents prose, gate 2b3 Phase 4.8.
