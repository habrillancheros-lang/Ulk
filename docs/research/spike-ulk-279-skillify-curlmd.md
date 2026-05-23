# Spike ULK-279 — getskillify.dev + wevm/curl.md

**Date** : 2026-05-23
**Auteur** : task-runner

---

## wevm/curl.md

**Verdict : ADOPT ✅** — déjà intégré (2026-05-07)

curl.md est en `priority: required` dans `framework/tools/cli-registry.json` depuis 2026-05-07 :
- Flag install : `./install.sh --with-curl-md`
- Protocole : `framework/agents/_shared/curl-md-protocol.md`
- Premier réflexe URL → Markdown pour tous les agents
- Fallback ordonné : curl.md → defuddle (HTML local) → WebFetch

Aucune action supplémentaire requise.

---

## getskillify.dev

**Source** : https://getskillify.dev (outil browser statique, pas de repo public identifié)

**Verdict : ADOPT-CONDITIONAL ⚠️**

### Ce que c'est

Outil browser statique (Jina AI backend) qui génère un `SKILL.md` complet depuis une URL :
- Frontmatter standardisé (name, description, usage patterns)
- Sections pitfalls + exemples
- Aucun backend propre, aucun log — clé API provider in-browser
- Pas de CLI, pas d'API publique

### Cas d'usage ulk

Accélérateur d'authoring pour bootstrapper une nouvelle skill communautaire à partir d'une documentation existante. Exemple : générer un premier `SKILL.md` pour un outil tiers, puis adapter au format ulk (`framework/community-skills/<name>/`).

### Pourquoi ADOPT-CONDITIONAL

| Critère | État |
|---------|------|
| CLI disponible | ❌ Browser-only |
| Intégration install.sh | ❌ Non applicable |
| Qualité output | Non testable sans navigateur — à valider manuellement |
| Dépendance Jina AI | ⚠️ Clé API requise, service tiers |
| Valeur pour ulk | ✅ Workflow skill authoring accéléré |

### Intégration ulk

Mention ajoutée dans `.claude/rules/agents-authoring.md` § Conventions :
> "Accélérateur d'authoring de skills : getskillify.dev — outil browser statique..."

Pas de flag install.sh ni d'entrée registry — outil manuel de référence pour les auteurs de skills.

### Tests

Tests URL non réalisés (accès navigateur interactif requis). À valider manuellement sur 2-3 URLs de skills ulk existantes avant adoption définitive.
