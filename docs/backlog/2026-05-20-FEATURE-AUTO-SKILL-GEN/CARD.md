---
title: Auto-skill generation — promotion pattern → skill via Auto Dream
type: feature
status: done
priority: medium
assigned: Mathieu Drouet
created: 2026-05-20
edited: 2026-06-04
source: docs/research/spectre-vs-ulk-2026-05-20.md (axe #2 de l'analyse Spectre)
related:
  - framework/agents/_shared/auto-dream-protocol.md
  - framework/agents/_shared/memory-protocol.md
  - framework/agents/session/47-lovecraft.md
  - framework/tools/hooks/auto-dream.sh
inspired_by: Codename-Inc/spectre — /spectre:evaluate (skill auto-generation post-eval)
description: Étendre Auto Dream avec une phase D6.5 "pattern promotion" qui détecte les patterns récurrents (≥ N occurrences cross-projet OU ≥ M occurrences même projet) dans docs/_memory/ et les promeut automatiquement en skills réutilisables sous ~/.claude/skills/auto-<slug>/. Les skills auto-générées se chargent dans toutes les sessions futures et capitalisent durablement les apprentissages. Inspiré de /spectre:evaluate qui combine architecture review + skill generation.
---

# Auto-skill generation — promotion pattern → skill

## Contexte

État actuel d'ulk (boucle mémoire, 2026-05-20) :

```
capture → distribute → surface → dream
   ↓          ↓           ↓        ↓
écrit     CLAUDE.md   lecture   nettoie
MEMORY    bloc vault  godspeed  doublons
.md                             obsolètes
```

**Ce qui marche** : la capture est solide, distribute projette dans `CLAUDE.md`, dream consolide.

**Ce qui manque** : un pattern qui revient dans 5 projets différents (ex : *« config ESLint Next.js + Tailwind v4 + types stricts »*) reste dans `docs/_memory/` comme entrée brute. Il faut le **relire à chaque session** pour qu'il s'applique. Chaque session paie le coût en tokens. Aucune capitalisation en *capacité* (skill invocable).

Spectre (`/spectre:evaluate`) résout ça d'une manière intéressante : à la fin d'un projet, le système génère **automatiquement des skills** depuis les patterns observés, et les recharge dans les sessions futures via le mécanisme standard.

> **Hypothèse Banner** : sur 6 mois d'usage ulk multi-projets, on accumule 50-100 patterns récurrents qu'on relit à chaque session via `lovecraft surface`. La promotion en skill réutilisable transforme cette relecture en lookup ciblé — économie estimée **3-8K tokens/session** sur les sessions denses.

## Pourquoi maintenant

| Question Banner | Réponse |
|-----------------|---------|
| **Pourquoi maintenant ?** | L'infra Auto Dream existe déjà (sandbox stricte, lock, background, scoped-write). Greffer la phase de promotion coûte peu. Plus on attend, plus le vault `docs/_memory/` grossit sans capitaliser. |
| **Risques (en faisant) ?** | Skills auto-générées de mauvaise qualité (faux positifs). Pollution de `~/.claude/skills/`. Comportements imprévus si une skill auto-générée contredit une skill bundlée. |
| **Risques (en ne faisant pas) ?** | Le vault `docs/_memory/` continue de gonfler. Le coût de surface croît linéairement. Ulk reste un système qui *se souvient* sans devenir un système qui *apprend*. |
| **Impact aval ?** | Toutes les sessions futures bénéficient des skills générées (multiplicateur d'effet). Réduit la charge sur surface/distribute. Alimente le retour utilisateur (« ulk apprend de mes habitudes »). |

## Architecture

### Position dans Auto Dream

Auto Dream actuel : pipeline **D1-D8** (scan → détection → promotion patterns → reconstruction MOC → rapport).

Ajout : **D6.5 — pattern-to-skill promotion**, entre D6 (promotion patterns récurrents en règles) et D7 (reconstruction MOC).

```
D1. scan vault
D2. détection incohérences (doublons, contradictions, obsolètes)
D3. normalisation horodatages
D4. archivage entrées obsolètes
D5. fusion doublons (≥ 0.85)
D6. promotion patterns récurrents → règles (existant)
D6.5. promotion patterns récurrents → skills réutilisables  ← NOUVEAU
D7. reconstruction 00-MOC.md
D8. rapport machine + reset state
```

### Détecteur de patterns

Critères de promotion (configurables via `~/.claude/state/auto-dream.json`) :

| Signal | Seuil défaut |
|--------|--------------|
| Mêmes 3+ mots-clés présents dans ≥ N entrées | N=3 |
| Distribution cross-projet (entrées ≥ M projets distincts) | M=2 |
| OU même projet, ≥ K occurrences | K=5 |
| Entrées suffisamment récentes (≥ 1 dans les 60 derniers jours) | obligatoire |
| Pas déjà couvert par une skill bundlée ou auto-générée | déduplication |

Pas de LLM lourd pour la détection — embedding léger (cosine sim) sur les sentences-transformers locaux si disponibles, sinon TF-IDF + extraction de mots-clés (jaccard). Fallback robuste : signature texte basique.

### Générateur SKILL.md

Pour chaque pattern promu :

1. **Synthèse** — LLM (haiku, effort=low) lit les entrées sources, produit :
   - `name` (slug : `auto-<topic>`)
   - `description` (1-2 lignes, en quoi cette skill aide)
   - `when_to_use` (3-5 bullets, conditions de déclenchement)
   - `procedure` (corps de la skill, étapes ou checklist)
   - `sources` (chemins des entrées memory ayant servi de base)

2. **Frontmatter standard** :
   ```yaml
   ---
   name: auto-tailwind-v4-config
   description: Configuration Tailwind v4 avec @theme inline pour projets ulk Next.js
   auto: true
   generated_at: 2026-05-20T03:14:00Z
   generated_by: auto-dream
   sources:
     - docs/_memory/tooling/2026-03-15-tailwind-v4-setup.md
     - docs/_memory/tooling/2026-04-02-tailwind-v4-theme-inline.md
     - docs/_memory/tooling/2026-05-10-tailwind-v4-purge-config.md
   confidence: 0.87
   ---
   ```

3. **Écriture** dans `~/.claude/skills/auto-<slug>/SKILL.md` (la sandbox d'écriture d'Auto Dream s'étend pour autoriser ce chemin spécifique).

### Sandbox étendue

Auto Dream actuel autorise écriture dans :
- `docs/_memory/**`
- `.claude/memory-archive/**`
- `.claude/state/auto-dream.json`
- `.ulk-reports/auto-dream-*.json`
- `CLAUDE.md` (bloc `<!-- vault:begin -->` uniquement)

Extension D6.5 ajoute :
- `~/.claude/skills/auto-*/SKILL.md` (chemin exact obligatoire, glob refusé)
- `~/.claude/skills/auto-*/references/` (sous-fichiers optionnels)
- `.ulk-reports/auto-dream-skills-<ts>.json` (rapport promotions)

Post-flight diff : toute écriture hors sandbox étendue → `🚨 SCOPE VIOLATION` + abandon promotion + log.

### Gouvernance utilisateur

| Commande | Effet |
|----------|-------|
| `lovecraft skill list` | Lister skills auto-générées (et leur confidence) |
| `lovecraft skill show <slug>` | Voir le contenu + sources |
| `lovecraft skill demote <slug>` | Retirer une skill auto-générée (déplace vers `~/.claude/skills/_demoted/<slug>/`) |
| `lovecraft skill promote <slug>` | Convertir auto-skill en skill stable (retire `auto: true`, déplace hors `auto-*/`) |
| `lovecraft skill freeze` | Bloque temporairement toute génération automatique (booléen dans state) |

### Audit & rollback

Rapport `.ulk-reports/auto-dream-skills-<ts>.json` :

```json
{
  "cycle_id": "2026-05-20T03:14:00Z",
  "promotions": [
    {
      "slug": "auto-tailwind-v4-config",
      "sources_count": 3,
      "confidence": 0.87,
      "tokens_consumed": 412,
      "skill_path": "~/.claude/skills/auto-tailwind-v4-config/SKILL.md"
    }
  ],
  "rejected": [
    {"slug": "auto-ci-pipeline", "reason": "below_confidence_threshold", "confidence": 0.62}
  ],
  "scope_violations": []
}
```

Rollback global : `lovecraft memory dream --rollback <cycle_id>` supprime toutes les skills générées par un cycle.

### Hook utilisateur de validation (opt-in)

`./install.sh --with-auto-skill-review` : au lieu d'écrire directement dans `~/.claude/skills/auto-*/`, écrit dans `~/.claude/skills/_pending/<slug>/` et notifie. L'utilisateur passe en revue puis `lovecraft skill accept <slug>` (déplace vers `auto-*/`).

Recommandé pour les premiers mois d'usage — peut être désactivé une fois la confiance établie.

## Critères d'acceptation

- [ ] Spec D6.5 ajoutée à `framework/agents/_shared/auto-dream-protocol.md`
- [ ] Détecteur patterns implémenté dans `framework/tools/auto-skill-detect.sh` (ou `.cjs`)
- [ ] Générateur SKILL.md (template + LLM call haiku/low) dans `framework/tools/auto-skill-generate.sh`
- [ ] Branche promotion câblée dans `framework/tools/hooks/auto-dream.sh` (après D6, avant D7)
- [ ] Commandes `lovecraft skill list|show|demote|promote|freeze` opérationnelles
- [ ] Sandbox étendue validée (post-flight diff testé sur scope violations)
- [ ] Hook opt-in `--with-auto-skill-review` (mode pending → review)
- [ ] Rapport `.ulk-reports/auto-dream-skills-<ts>.json` produit
- [ ] Doc utilisateur dans `CLAUDE.md` section *Auto Dream* (sous-section *Auto-skill generation*)
- [ ] Spike : faire tourner sur le vault `docs/_memory/` actuel d'ulk, vérifier les skills proposées, compter faux positifs

## Estimation effort

| Étape | Effort |
|-------|--------|
| Spec D6.5 dans protocole | 1h |
| Détecteur patterns (TF-IDF + jaccard) | 3h |
| Générateur SKILL.md (template + LLM haiku) | 2h |
| Commandes `lovecraft skill *` | 2h |
| Sandbox étendue + post-flight diff | 2h |
| Hook opt-in review mode | 1h |
| Rapport + spike sur vault actuel | 2h |
| Doc utilisateur | 1h |

**Total : 14-16h** — étalable sur 2 sprints (D6.5 spec + détection, puis génération + gouvernance).

## Dépendances

- Auto Dream installé (`./install.sh --with-auto-dream`)
- Lovecraft (47) avec mémoire active (vault `docs/_memory/` peuplé)
- LLM haiku disponible (effort low) pour la synthèse — coût marginal (~$0.001/promotion)
- Optionnel : sentence-transformers local pour embeddings (sinon TF-IDF suffit)

## Risques & mitigations

| Risque | Mitigation |
|--------|------------|
| Skills auto-générées de mauvaise qualité | Confidence threshold 0.75 par défaut · mode review opt-in les 3 premiers mois · `demote` simple |
| Contradiction entre auto-skill et skill bundlée | Préfixage obligatoire `auto-` rend la collision visible · check au load (Claude Code affiche les conflits) |
| Coût LLM caché qui dérive | Tracking dans `.ulk-reports/` · plafond mensuel `auto_skill_max_promotions_per_cycle` (défaut 5) |
| Pollution `~/.claude/skills/` après 6 mois | Auto-démotion si skill non-invoquée pendant 90j (signal usage via `accountability.jsonl`) |
| Sandbox bypass via path traversal | Validation stricte du slug (regex `^[a-z0-9-]+$`) + path canonicalization avant écriture |
| Faux positifs sur vault petit (peu de projets) | Désactivé par défaut si vault < 20 entrées · message clair quand inactif |

## Notes Banner

> Cette feature transforme ulk de système *qui se souvient* en système *qui apprend*. C'est l'inverse de l'amplification de bruit : on prend ce que le vault répète et on en fait une capacité invocable.
>
> Le risque principal n'est pas technique, c'est la **confiance**. Si la première skill auto-générée est mauvaise, l'utilisateur perd confiance dans tout le mécanisme. Donc : mode review opt-in par défaut les 3 premiers mois + spike obligatoire sur le vault actuel d'ulk avant release.
>
> **Anti-pattern à éviter** : ne PAS générer des skills à chaque cycle dream. La majorité des cycles ne produiront aucune promotion (c'est normal — le pattern doit être *durable*). Mieux vaut zéro promotion qu'une promotion bruyante.
>
> **Synergie avec carte #1 (handoff)** : HANDOFF.md mentionne quelles auto-skills sont actives pour ce projet → l'utilisateur voit ce que ulk a appris de lui sans avoir à le demander. Boucle de confiance.

## Changelog

- 2026-05-20 · claude · création spec backlog depuis analyse Spectre vs ulk (axe #2)
