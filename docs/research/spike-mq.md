---
title: "SPIKE — mq (Markdown Query Language)"
date: 2026-06-12
measured: TBD
status: OPEN
verdict: TBD
epic: Token Optimizers / CLI Registry
debloque: "INTG-mq (entrée cli-registry recommended) · _shared/mq-protocol.md (si ADOPT)"
tags: [spike, tokens, cli, markdown, query, extraction]
---

# SPIKE — mq (Markdown Query Language)

## Objectif

Décider si `mq` (jq-pour-Markdown, Rust, MIT — github.com/harehare/mq) mérite une
place dans `framework/tools/cli-registry.json`, et sur **quel usage précis**.

Hypothèse à valider : *extraire une section ciblée d'un fichier Markdown via une
requête déclarative coûte moins de tokens (et/ou moins de code) que les deux
approches actuelles* :
1. `Read` du fichier entier par un agent quand il ne lui faut qu'une section ;
2. parsing Markdown ad-hoc en Node dans `framework/cheatheet/*.cjs`.

Profil identique à `/symbols` (LSP TS, −40 à −74% sur fichiers > 150L) mais pour
le Markdown — c'est l'angle token economy qui justifie le spike, pas la nouveauté.

---

## Contexte

`mq` = langage de requête type `jq` sur des documents Markdown. CLI Rust, MIT,
mono-mainteneur. Features : extraction de headings / code blocks / links / tables,
transformations, REPL, LSP, extension VSCode, debugger (experimental). Le README
met explicitement en avant les use cases *« LLM Workflows »* et *« LLM Input
Generation »*.

Installation : script curl · `cargo install` · binaires macOS/Linux/Windows ·
Homebrew · Docker.

ulk est massivement Markdown-centric, d'où plusieurs points de contact :
- 77 agents en `framework/agents/**/*.md`
- `docs/todo.md` (Kanban) · `docs/backlog/*/CARD.md` (Faru)
- generators `framework/cheatheet/generate-{registry,commands,credits}.cjs`
- `registry.md` (human-readable, régénéré)

### Nuance importante (frontmatter ≠ Markdown)

`mq` opère sur le **corps Markdown** (headings, code blocks, tables, links), **pas
sur le frontmatter YAML**. Or `generate-registry.cjs` parse précisément le
frontmatter YAML des agents (cf. `parseFrontmatter()` custom, lignes 22+). Donc :
- mq **ne remplace pas** le parser frontmatter des generators ;
- mq pourrait aider sur le **rendu** (extraction/transformation de sections de
  `registry.md`, agents body, CARD.md) — périmètre à confirmer dans la mesure.

Cette nuance déplace le centre de gravité du spike vers l'usage **agent runtime**
(extraction de section ciblée) plutôt que **build-time** (generators).

---

## Cas de test (fichiers réels du repo)

| # | Cas | Fichier(s) | Comparé à |
|---|-----|-----------|-----------|
| A | Extraire **une** section d'un agent (ex. `## Workflow` de `25-bruce.md`) | `framework/agents/**/25-bruce.md` | `Read` fichier entier |
| B | Lister les colonnes/cards d'un Kanban | `docs/todo.md` | `Read` + `Grep` |
| C | Extraire une section précise d'un CARD Faru | `docs/backlog/*/CARD.md` | `Read` fichier entier |
| D | Extraire la table des agents pivots | `CLAUDE.md` / `registry.md` | parsing Node / `Grep` |
| E | (build-time) simplifier un bout de `generate-registry.cjs` | `framework/cheatheet/*.cjs` | parser Node existant |

---

## Protocole de mesure

```bash
# Install isolée (ne pas committer le binaire)
cargo install mq-cli   # ou: brew install harehare/tap/mq  (vérifier le nom exact)
mq --version

# Cas A — section ciblée vs fichier entier
wc -c framework/agents/**/25-bruce.md                 # taille totale (proxy tokens)
mq '.h1 | select(contains("Workflow"))' framework/agents/**/25-bruce.md | wc -c
# → ratio extrait/total = économie potentielle si l'agent ne veut que cette section

# Cas D — extraction de table
mq '.table' registry.md | wc -c
```

Métriques à reporter par cas :
- **octets extrait / octets fichier entier** (proxy direct du gain tokens runtime)
- **lignes de code** mq vs Node/Grep équivalent (pour les cas build-time)
- **friction** : le DSL fait-il le job en 1 expression, ou faut-il pipe + post-traitement ?

Seuil d'intérêt : un cas n'est « gagnant » que si gain ≥ 40% octets **et** la
requête tient en une expression lisible (sinon `Grep`/`Read` partiel suffit).

---

## Critères de décision

**ADOPT (entrée registry `recommended` + protocole)** si ≥ 2 cas runtime (A/B/C/D)
montrent ≥ 40% d'économie avec une requête simple, ET la courbe d'apprentissage du
DSL reste raisonnable pour des hints d'agents.

**ADOPT-CONDITIONAL** si le gain n'apparaît que sur un usage niche (ex. uniquement
les gros agents > 200L) → documenter comme outil opt-in ponctuel, pas en base.

**REJECT** si :
- `Grep -A/-B` + `Read` partiel (offset/limit) couvrent déjà les cas sans nouveau DSL ;
- le gain octets ne dépasse pas ~20% en pratique ;
- la friction (pipes, post-traitement) annule l'économie.

---

## Réserves connues (avant mesure)

- **Redondance partielle** : `pandoc` (déjà `required`) couvre la *conversion* ;
  `Grep`/`Read offset/limit` couvrent déjà beaucoup d'extraction. mq doit prouver
  un delta net, pas juste « ça marche aussi ».
- **DSL de plus** : un langage à documenter (`_shared/mq-protocol.md`) et à enseigner
  aux agents. Coût cognitif réel.
- **Frontmatter hors périmètre** (cf. ci-dessus) → n'aide pas les generators sur leur
  cœur de métier.
- **Maturité** : mono-mainteneur, debugger experimental. Acceptable pour un outil
  local en lecture seule, à noter pour tout usage en CI.

---

## Décision

> _À remplir après mesure._ Mettre à jour `status:` (OPEN→CLOSED), `verdict:`,
> `measured:`, et — si ADOPT — ouvrir l'entrée `cli-registry.json` + le protocole
> `_shared/mq-protocol.md`, avec hints d'invocation sur les agents lecteurs de docs
> (shuri 01, task-runner 04, strange 16) et sur les generators cheatheet si le cas E
> se confirme.
