---
titre: "Les 86 agents d'ulk : top 10 disséqués + strate 2026 + hors top 10"
slug: agents-majeurs
type: blog
ordre: 4
date: 2026-05-04
auteur: math.drouet
tags: [ulk, agents, claude-code, references-culturelles]
duree_lecture: 22 min
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - framework/agents/orchestrators/25-bruce.md
  - framework/agents/orchestrators/50-tony.md
  - framework/agents/session/63-jean-claude.md
note_references: |
  Les noms d'agents ne sont pas tous documentés explicitement comme références dans le repo.
  Confirmées par l'auteur (math.drouet) :
    - Bruce (25) = autre nom du chien de l'auteur (qui s'appelle aussi Ulk, comme le framework)
    - Godspeed (00) = groupe Godspeed You! Black Emperor
  Pour Tony (50), aucune référence Stark / Iron Man / Marvel n'est à utiliser
  (consigne explicite de l'auteur). L'origine du nom Tony n'est pas documentée.
  Les autres attributions sont des hypothèses basées sur le rôle ; signalées
  comme telles dans le texte.
---

# Les 86 agents d'ulk : top 10 disséqués + strate 2026 + hors top 10

ulk compte **86 agents** (registry.json `count: 86`, max number = 63 jean-claude, prochain libre = 64). Pour démarrer, **10 suffisent**. Cet article les détaille un par un, puis présente la strate ajoutée en 2026, puis liste les autres agents importants.

C'est volontairement long : **un moment dédié à la présentation des agents**, comme demandé par les retours utilisateurs.

## Vue d'ensemble — les 12 catégories

Décompte par catégorie (source : `jq` sur registry.json) :

| Catégorie | N | Rôle |
|---|---|---|
| `audit` | 17 | Sargeras, ED-209, Killbill, context-audit, gandalf, etc. |
| `vps` | 17 | Ops VPS (opt-in `--with-vps`) |
| `frontend` | 10 | Brique, Stark, Agathe, Frodo, Alex, etc. |
| `session` | 10 | Godspeed, 2b3, Robocop, Xavier, jean-claude, etc. |
| `orchestrators` | 6 | Bruce, Tony, Lovecraft, project-decomposer, blackemperor, mdr |
| `docs` | 6 | Shuri, Strange, Friday, obsidian-vault, etc. |
| `deploy` | 6 | |
| `analyze` | 5 | |
| `mobile` | 3 | |
| `routines` | 2 | Routine 53, CI Guard 54 |
| `sync` | 2 | Bifrost, etc. |
| `test` | 2 | |

7 phases parcourues (frontmatter `phase:`) : `define`, `plan`, `build`, `verify`, `review`, `ship`, `orchestrator`. Grille : `framework/agents/_shared/phase-grid.md`.

## Tableau récapitulatif — top 10

| # | Agent | Catégorie | Modèle | Rôle |
|---|---|---|---|---|
| 25 | Bruce | orchestrators | opus | Point d'entrée principal — auto-route vers les bons agents |
| 00 | Godspeed | session | sonnet | Diagnostic projet rapide |
| 50 | Tony | orchestrators | opus | Engineer-in-chief : brief → stack + archi + timing |
| 08 | 2b3 | session | sonnet | Checkpoint commit avec hygiène |
| 45 | Sargeras | audit | opus | Audit omniscient 10 axes |
| 01 | Shuri | docs | sonnet | Pipeline doc : spec → todo → sync |
| 11 | Robocop | session | opus | Détection et fix d'erreurs |
| 47 | Lovecraft | orchestrators | opus | Doc Obsidian + Knowledge Vault Loop |
| 57 | Xavier | session | sonnet | Vérificateur de contexte de travail |
| 56 | Killbill | audit | opus | Cost killer Vercel/GitHub/Neon |

Source : `framework/agents/registry.json` filtré sur ces 10 noms.

---

## 1. Bruce (25) — Point d'entrée

**Catégorie** : orchestrators · **Phase** : orchestrator · **Modèle** : opus

### Origine du nom

**Bruce est l'autre nom du chien de l'auteur.** Le chien s'appelle aussi *Ulk* — qui a donné son nom au framework. L'agent point d'entrée porte donc le second prénom du même chien : Bruce.

Cohérent avec le rôle (orchestrateur principal, premier agent appelé, le « patron » du framework), sauf que la référence est domestique, pas pop culture. Source : confirmation de l'auteur (math.drouet), avril 2026.

### Rôle

Bruce est l'agent à appeler quand on ne sait pas quel agent appeler. Il :

1. Détecte l'état du projet (existe-t-il ? a-t-il une spec ? une todo ? des tests ?).
2. Appelle Godspeed (00) pour un diagnostic technique.
3. Décide quel agent invoquer ensuite (Tony pour archi, Shuri pour doc, Sargeras pour audit, etc.).

**Invocation** : `/ulk:bruce` · `"bruce"` · `"orchestrate"` · `"démarre"`

**Sortie type** : un plan en 3-5 étapes avec délégations explicites (« je passe la main à Tony pour la stack, puis Shuri prendra le relais sur la doc »).

**Quand l'utiliser** : nouveau projet, reprise de projet, doute sur la prochaine étape.

---

## 2. Godspeed (00) — Diagnostic

**Catégorie** : session · **Phase** : review · **Modèle** : sonnet

### Référence culturelle

**Godspeed You! Black Emperor**, groupe de post-rock canadien (Montréal, formé en 1994). Musique instrumentale longue, cinématique, montée progressive — exactement le genre d'ambiance d'un scan complet de projet : ça commence calme, ça monte, ça révèle l'ampleur.

Cohérence interne du framework : l'agent **Blackemperor (18)**, orchestrateur multi-modes, est très probablement nommé d'après le même groupe (deuxième moitié du nom). Source : confirmation de l'auteur (math.drouet) pour Godspeed.

### Rôle

Sous-agent diagnostic. Scanne le projet, détecte :

- La stack (langages, frameworks, package manager).
- L'état (greenfield, en cours, abandonné, prod).
- La présence de tests, CI, doc.
- Les fichiers clés (`spec.md`, `todo.md`, `CLAUDE.md`, `package.json`).
- Les CLIs disponibles (`gh`, `vercel`, `node`, `claude`, `notesmd-cli`, `pandoc`).
- Les LLM locaux disponibles (apfel, ollama gemma3:1b).
- Les skills installées (Figma, Swift, Flutter, Obsidian/kepano).

**Invocation** : généralement appelé par Bruce. Peut être invoqué directement via `/ulk:godspeed`.

**Sortie type** : rapport structuré (Markdown) avec scores et recommandations.

**Quand l'utiliser** : avant toute décision archi ou refacto. Cloud routine recommandée : weekly Monday matin.

---

## 3. Tony (50) — Engineer-in-chief

**Catégorie** : orchestrators · **Phase** : define · **Modèle** : opus

### Origine du nom

Origine non confirmée par l'auteur. Le label fonctionnel du registre est *« engineer-in-chief »* (cf. `framework/agents/orchestrators/50-tony.md`). **Consigne explicite** : ne pas associer Tony à Stark / Iron Man / Marvel — l'agent Stark (58) occupe ce namespace.

### Rôle

Tony analyse un brief ou une intention et propose, via questionnaire :

- Stack recommandée (langages, frameworks, BDD, hosting).
- Architecture (monorepo, micro-services, monolithe modulaire).
- Timing (estimation de phases, jours/h-personne).

Deux modes :

- **from-scratch** — nouveau projet, questionnaire complet.
- **audit stack existante** — recommander des évolutions (migration, refacto, dette).

Handoff automatique vers **Stark (58)** (design system) si pertinent, puis **Shuri (01)** pour la doc.

**Détection Managed Agents** : si `--with-managed-agents` est actif, Tony peut suggérer de porter certains audits vers les sessions cloud Anthropic.

**Invocation** : `/ulk:tony` · `"tony"` · `"engineer"` · `"architect"` · `"recommend stack"`

**Quand l'utiliser** : début de projet, ou pivot tech sur projet existant.

---

## 4. 2b3 (08) — Checkpoint

**Catégorie** : session · **Phase** : ship · **Modèle** : sonnet

### Référence culturelle

**2 Be 3** — boys band français des années 90 (Filip Nikolic, Frank Delay, Adel Kachermi). Leur tube *« Partir un jour »* contient le refrain *« Partir un jour, sans retour »* — exactement ce qu'on fait à la fin d'une session : on commit, on capture la mémoire, et on part (`/clear`).

Lecture alternative : **2B** de *NieR:Automata*, androïde méthodique qui exécute un protocole précis. La méthodique de l'agent (typecheck → lint → tests → secrets → todo → commit → mémoire) colle aussi.

L'attribution exacte n'est pas documentée. Vu le contexte francophone du projet, **2 Be 3 est probable**.

### Rôle

Agent de checkpoint. À la fin d'une session, 2b3 :

1. Vérifie l'état git (`git status` propre).
2. Lance le typecheck strict, le lint, les tests.
3. Scanne les secrets (token API, clé privée).
4. Met à jour `docs/todo.md` (Kanban Obsidian).
5. Capture la mémoire vers le vault (`MEMORY.md` → `docs/_memory/`) via Lovecraft (Phase 5.7).
6. Propose un message de commit — peut déléguer à un **LLM local apfel/ollama**, gratuit, **0 token Claude**.
7. Délègue éventuellement à `/commit` (plugin officiel Anthropic).
8. (Si `--with-accountability` actif) Génère un résumé du JSONL d'audit trail.

**Invocation** : `/ulk:2b3` · `"2b3"` · `"checkpoint"`

**Quand l'utiliser** : avant un `/clear`, avant une pause, fin de journée. Cloud routine recommandée : daily 18 h.

---

## 5. Sargeras (45) — Audit omniscient

**Catégorie** : audit · **Phase** : review · **Modèle** : opus

### Référence culturelle

**Sargeras**, le Titan déchu, leader de la Légion Ardente dans l'univers *Warcraft* (Blizzard). Il voit tout, sait tout, juge tout — un dieu omniscient et impitoyable. L'agent applique la même logique : audit 10 axes, rien ne lui échappe, le rapport est sans complaisance.

Le label « audit omniscient » du registre est un clin d'œil direct à la nature divine du personnage.

### Rôle

Audit complet 10 axes. Auto-détecte la stack, la structure, les conventions. Produit un rapport exhaustif :

1. **Sécurité** (secrets, dépendances vulnérables, OWASP top 10).
2. **Performance** (bundle size, requêtes N+1, lazy loading).
3. **Architecture** (couplage, cohésion, dépendances cycliques).
4. **Tests** (couverture, qualité, mocks abusifs).
5. **Doc** (à jour, cohérente, exhaustive).
6. **Code quality** (duplication, complexité cyclomatique).
7. **CI/CD** (workflows, secrets, cache).
8. **Accessibilité** (frontend : alt, aria, contrastes).
9. **Coûts cloud** (delegation à Killbill 56).
10. **Conformité** (delegation à ED-209 52 pour la sécurité avancée).

**Invocation** : `/ulk:sargeras` · `"sargeras"` · `"audit omniscient"` · `"etat des lieux"`

**Sortie type** : rapport Markdown avec scores 0-100 par axe, violations listées, recommandations priorisées.

**Quand l'utiliser** : trimestriel sur projet en prod, ou avant une release majeure. Recommandé en cloud routine hebdomadaire (cf. agent Routine 53). **Disponible aussi en Managed Agent** : `ulk ma sargeras "..."`.

---

## 6. Shuri (01) — Pipeline doc

**Catégorie** : docs · **Phase** : define + plan · **Modèle** : sonnet

### Référence culturelle

**Shuri**, princesse du Wakanda, sœur de T'Challa (Marvel — *Black Panther*). Génie scientifique en chef, elle conçoit la technologie du royaume et **documente tout**. Le rôle de l'agent — produire spec, todo et synchroniser README/CLAUDE.md — est précisément le travail de chercheuse-ingénieure-documentaliste de Shuri dans le canon Marvel.

Numéroté `01` (premier agent fonctionnel après Godspeed `00`) : la doc est la fondation.

### Rôle

Pipeline documentaire unifié. Fusionne plusieurs anciens agents (spec-writer, todo-generator, sync-local, kanban-converter). Modes :

- `analyze` — analyse projet pour doc reverse.
- `spec` — génère/met à jour `docs/spec.md` (frontmatter Obsidian + wikilinks + callouts).
- `todo` — génère/met à jour `docs/todo.md` (format plugin Obsidian Kanban).
- `sync` — propage spec/todo dans `CLAUDE.md` et `README.md`.

CLIs préférées (depuis 2026-04-29) : `notesmd-cli daily|create|print|search|frontmatter|move` (headless, ne nécessite pas l'app Obsidian ouverte). Voir `_shared/obsidian-doc-protocol.md`.

**Invocation** : `/ulk:shuri` · `"shuri"` · `"spec"` · `"todo"` · `"sync doc"`

**Quand l'utiliser** : à chaque évolution majeure de scope ou archi.

---

## 7. Robocop (11) — Detective error fix

**Catégorie** : session · **Phase** : review · **Modèle** : opus

### Référence culturelle

**RoboCop** (Paul Verhoeven, 1987). Alex Murphy, flic de Detroit tué en mission, ressuscité en cyborg avec trois directives : *« Serve the public trust. Protect the innocent. Uphold the law. »* L'agent ressuscite un build mort : il intervient quand un test passe au rouge, qu'un runtime crashe, qu'une compil casse.

Sa version « plus violente » dans le canon ulk est **ED-209** (52, audit sécurité) — le robot bipède adverse du film, beaucoup plus brutal. Cohérence : `Robocop = fix · ED-209 = audit sécu profond`.

### Rôle

Détective et fixer d'erreurs. Couvre :

- Runtime errors.
- Compilation errors.
- Test failures.
- Lint violations.

Peut travailler directement sur la console ou via une issue GitHub (`gh issue view`).

**Invocation** : `/ulk:robocop` · `"robocop"`

**Quand l'utiliser** : pile d'erreur incompréhensible, build cassé, test rouge.

**Cloud routine recommandée** : trigger `check_suite.completed` (failed) — Robocop tente un fix automatique sur CI rouge. Voir aussi **CI Guard (54)** pour le même pattern via Managed Agents.

---

## 8. Lovecraft (47) — Doc Obsidian + Knowledge Vault Loop

**Catégorie** : orchestrators · **Phase** : orchestrator · **Modèle** : opus

### Référence culturelle

**H.P. Lovecraft** (1890-1937), écrivain américain de l'horreur cosmique, créateur du Mythe de Cthulhu. Son œuvre tourne autour de **livres interdits et savoirs anciens** : le *Necronomicon* (grimoire fictif), les bibliothèques de Miskatonic University, les vaults de connaissance que des générations protègent.

Parfait pour un agent dont le rôle est de **gérer un vault Obsidian** (vault = caveau, en anglais) et un Knowledge Vault Loop entre sessions. L'idée : la mémoire de tes projets vit dans un grimoire qu'on consulte avant chaque session.

### Rôle

Super-agent doc Obsidian-first. Modes :

- `full` — pipeline complet (analyse + restructuration + sync).
- `audit` — analyse + remise en état.
- `sync` — mise à jour vault.
- `init` — nouveau projet.
- `harmonize` — détection d'état + migration + complétion intelligente.
- `requirements` — liste outils nécessaires.
- `memory` — boucle mémoire automatique.

Coordonne : Shuri (01), Strange (16), Friday (09), obsidian-vault (39).

### Knowledge Vault Loop (3 commandes)

| Commande | Action |
|---|---|
| `lovecraft memory capture` | `MEMORY.md` racine → `docs/_memory/<categorie>/` |
| `lovecraft memory distribute` | `docs/_memory/` → bloc `<!-- vault:begin -->` dans `CLAUDE.md` |
| `lovecraft memory surface` | Résumé read-only pour Godspeed/Bruce/Gandalf |

Auto-intégration : 2b3 (Phase 5.7) capture, Godspeed (Phase 1.5) surface, Gandalf (Phase 5) audite la santé. Activation : `ulk install --with-memory-loop`.

**Invocation** : `/ulk:lovecraft` · `"lovecraft"` · `"doc hub"` · `"vault complet"` · `"lovecraft memory"` · `"lovecraft harmonize"`

**Quand l'utiliser** : projet Obsidian-first, doc legacy à migrer, mémoire entre sessions à activer.

**Disponible aussi en Managed Agent** : `lovecraft-memory-capture` peut tourner en cron daily 8 h sans machine locale.

---

## 9. Xavier (57) — Vérificateur de contexte de travail

**Catégorie** : session · **Phase** : review · **Modèle** : sonnet

### Référence culturelle

**Professeur Charles Xavier** (Marvel — *X-Men*), télépathe le plus puissant du monde, fondateur de l'École Xavier pour jeunes surdoués. Son don : **lire les esprits**, savoir qui est vraiment là, dans quel état. L'agent fait pareil sur ta machine : il lit le contexte de travail (repo, comptes, machine, restrictions) et te dit si tu es bien là où tu crois être.

Le registre l'appelle d'ailleurs explicitement *« Professeur Xavier »* (`framework/agents/registry.json`).

### Rôle

Vérifie qu'on est sur le bon projet, les bons comptes (GitHub, Vercel, npm), la bonne machine, les bonnes restrictions. Lit/écrit une carte `.claude/xavier.md` par projet.

Hook opt-in : `ulk install --with-xavier-hook` — au démarrage de session, Xavier affiche une carte contexte + mini-diff sans consommer de tokens Claude.

**Invocation** : `/ulk:xavier` · `"xavier"` · `"professeur xavier"` · `"context check"`

**Quand l'utiliser** : début de session si on jongle entre plusieurs comptes/projets, ou avant une opération sensible (deploy prod, push npm).

---

## 10. Killbill (56) — Cost killer

**Catégorie** : audit · **Phase** : ship · **Modèle** : opus

### Référence culturelle

**Kill Bill** (Quentin Tarantino, 2003-2004). La Mariée (Beatrix Kiddo) traque une liste de cibles, une par une, avec une précision chirurgicale. L'agent fait exactement ça : il dresse la liste des ressources cloud qui coûtent inutilement de l'argent, et il les exécute — pause Vercel, suppression Neon, désactivation runner GitHub — en mode killswitch réel.

Le mode `--dry-run` par défaut est l'équivalent du *« Wiggle your big toe »* : on prépare le coup avant de l'asséner.

### Rôle

Cost killer avec **killswitch réel**. Audite Vercel + GitHub + Neon, chiffre le gaspillage, propose un plan, puis exécute le kill (pause ou suppression de ressources). Mode `dry-run` par défaut.

**Invocation** : `/ulk:killbill` · `"killbill"` · `"kill cost"` · `"killswitch cout"`

**Sortie type** :

```
Vercel  : 3 projets dormants → $42/mois économisables
GitHub  : 2 actions runners auto-renouvelés → $18/mois
Neon    : 1 db dev jamais accédée depuis 90 jours → $25/mois
TOTAL   : $85/mois économisables
Plan    : pause projet acme-old, supprimer runner-debug, suppr db neon-staging-2
[DRY RUN — ajouter --execute pour appliquer]
```

**Quand l'utiliser** : audit mensuel des coûts cloud, ou alerte facture qui dérive.

**À venir (ULK-184/185/186, P1 backlog)** : extension pour suivre les **coûts API Claude** eux-mêmes (hook PreToolUse, rapport mensuel `/killbill api-budget`, alerte coût pré-audit dans Bruce).

---

## La strate 2026 — agents récents (à présenter explicitement)

Six agents ajoutés ou consolidés en 2026, complémentaires à la strate technique historique :

### Stark (58) — designer-en-chef

**Catégorie** : frontend · **Phase** : define + plan · **Modèle** : opus

Transforme un brief de marque, une URL, des screenshots ou une codebase en système de design complet via la skill **Hue** (bundlée par défaut). Modes : `from-scratch` (nouveau design system) et `audit` (extraction du langage visuel implicite).

**Sortie** :

- `design-model.yaml` (palette, typo, échelle d'espacement, radii, brand voice)
- `tokens.css` (variables CSS prêtes à utiliser)
- 6 composants prévisualisés en HTML statique avant toute ligne de TS

**Handoff** vers **Brique (01 frontend)** pour l'implémentation en composants Astro/React/Vue.

Référence culturelle : le fichier source cite *« Sometimes you gotta run before you can walk. »* — la phrase est attribuée à Tony Stark dans *Iron Man* (2008). Note importante : malgré la citation, l'auteur a indiqué que **Tony (50, engineer-in-chief)** ne doit PAS être associé à Stark/Iron Man — Stark (58) est l'agent qui occupe ce namespace.

### Alex (59) — conseiller-auditeur musitech

**Catégorie** : conseil · **Phase** : review · **Modèle** : opus

Conseil et audit Laravel + IA + APIs musicales (Spotify, Apple Music, Deezer, Beatport). Origine du nom : à confirmer.

### Agathe (60) — DA (directrice artistique)

**Catégorie** : frontend · **Phase** : review · **Modèle** : opus

Garante du goût, du design system et de la mise en page. Modes : review, conseil, garante. Complémentaire à Stark (génération) et Brique (implémentation) — Agathe **valide le résultat** avec un œil de DA.

Origine du nom : à confirmer.

### mdr (61) — Senior Product Strategist

**Catégorie** : orchestrators · **Phase** : define + plan · **Modèle** : opus

Strate produit / business / UX, complémentaire à Tony (technique) et Stark (design). Modes : audit, advise, llm-integration, roadmap.

Couvre : positionnement, jobs-to-be-done, métriques produit (NSM, North Star), roadmap RICE/MoSCoW/ICE, intégration LLM dans un produit existant.

### Frodo (62) — auditeur générationnel

**Catégorie** : frontend · **Phase** : review · **Modèle** : opus

Audit générationnel : 5 cohortes (Boomers, Gen X, Millennials, Gen Z, Gen Alpha) × 5 dimensions UX (lisibilité, navigation, rythme, langage, accessibilité). Code + rendu. Skill canonique `docs/generational-audit/`.

Référence culturelle probable : *Le Seigneur des Anneaux* (Tolkien) — Frodo, porteur d'un fardeau (l'audit) à travers plusieurs « peuples » (cohortes générationnelles).

### jean-claude (63) — agent support virtuel

**Catégorie** : session · **Phase** : review · **Modèle** : sonnet

Triage et réponse aux issues entrantes depuis Claude Code :

- **GitHub Issues** via `gh issue list` / `gh issue view`
- **Linear** via `framework/tools/linear.sh` (fallback MCP)

Catégorise (bug / feature request / question / support), suggère un label, propose une réponse. Wiré dans Bruce et 2b3.

Référence culturelle probable : Jean-Claude Van Damme — le « héros prêt à intervenir » sur tout ticket entrant.

**Sortie type** :

```
[jean-claude] 3 issues GitHub ouvertes ces dernières 24h
  #42 — bug : sync.ts plante si compte Insta privé
        → label suggéré : bug · severity:medium
        → réponse proposée : 4 lignes (demande logs + version Node)
  #43 — feature request : support Threads (Meta)
        → label : enhancement · roadmap:Q3
        → réponse : redirige vers la discussion #15
  #44 — question : comment forcer un re-sync ?
        → label : question · doc-update
        → réponse : pointe vers README section "Manual sync"
[Appliquer ? Y/n/edit]
```

**Quand l'utiliser** : daily, ou cloud routine `daily 09:00`, ou webhook GitHub `issues.opened`.

---

## Hors top 10 mais à connaître (avec référence culturelle)

- **Strange (16)** — *Doctor Strange* (Marvel), maître des arts mystiques. Remonte le temps, reverse-engineer la réalité. Logique : reverse doc depuis le code + reverse-engineering de prompts (mode `prompt`).
- **Blackemperor (18)** — très probablement la deuxième moitié de **Godspeed You! Black Emperor** (cf. agent Godspeed 00). Multi-modes (audit, legacy, release, review, ship) — un seul agent qui orchestre plusieurs visages.
- **ED-209 (52)** — le bipède de combat de *RoboCop* (1987). Plus brutal que Robocop. Logique : audit sécurité dédié (OWASP top 10, secrets, dépendances), sans pitié. **Disponible en Managed Agent** : `ulk ma ed209`.
- **Routine (53)** — pas de référence pop évidente, label fonctionnel (« cloud routines »). Architecte des sessions cron / webhook.
- **CI Guard (54)** — fonctionnel (CI/CD auto-fix). **Disponible en Managed Agent** sur webhook `check_suite.completed (failed)`.
- **Context Audit (55)** — fonctionnel. Skill `/context-audit` — score de santé contexte 0-100.
- **Gandalf (34)** — *Le Seigneur des Anneaux* (Tolkien). *« You shall not pass »* — Gandalf garde le pont. L'agent garde les 4 règles d'hygiène de contexte ; il bloque les sessions qui dérivent.
- **Friday (09)** — origine non confirmée. Plusieurs lectures possibles (jour de la semaine, *Robinson Crusoé*, IA d'assistance dans la pop culture). À documenter avec l'auteur.
- **Sensei (38)** — le maître japonais. Mode apprentissage, explique le code.
- **Bifrost (21)** — le pont arc-en-ciel d'Asgard (mythologie nordique / *Thor* Marvel). Sync entre mondes (Linear, Notion, GitHub).
- **Rodin (46)** — *Auguste Rodin*, sculpteur français, *Le Penseur*. Méthode socratique : creuser par questions.
- **project-decomposer (35)** — fonctionnel. Transforme un `docs/todo.md` en `docs/prompts.md` (12 prompts auto-suffisants).
- **task-runner (04)** — fonctionnel. Exécute la liste des prompts de project-decomposer (utilise LLM local pour les micro-tâches).
- **brique (01 frontend)** — fonctionnel. Implémente les composants depuis le design Stark.
- **obsidian-vault (39)** — fonctionnel. Gère le vault Obsidian-compatible, coordonné par Lovecraft.

## Ordre d'apprentissage recommandé

1. **Bruce** — savoir l'invoquer.
2. **Godspeed** — comprendre le rapport.
3. **Shuri** + **2b3** — installer le rituel doc + commit.
4. **Tony** — sur le prochain projet from-scratch.
5. **Sargeras** + **Killbill** — sur projet existant en prod.
6. **Robocop** + **Xavier** — au quotidien.
7. **Lovecraft** — quand on veut activer la mémoire entre sessions.
8. **Stark** + **Agathe** — sur projet front qui a besoin d'un design system.
9. **mdr** + **Frodo** — strate produit/UX.
10. **jean-claude** — quand le repo prend des issues.
11. **Managed Agents** (`ulk ma sargeras`, `ulk ma ed209`) — quand on veut que ça tourne sans soi.

## Pourquoi des noms pop culture ?

Trois bénéfices observables :

1. **Mémorisation** : *« lance Bruce »* est plus court que *« lance l'orchestrateur de routage principal »*.
2. **Cohérence métaphorique** : Robocop fixe, ED-209 audite la sécurité — les deux du même univers, hiérarchie de violence claire.
3. **Plaisir d'usage** : appeler Killbill pour économiser 85 $/mois est plus engageant que `cost-killer-vercel-github-neon`.

Limite : la référence doit être **partagée par l'équipe**. Sur un projet international, Sargeras (Warcraft) ou 2 Be 3 (boy band français) peuvent ne pas parler à tout le monde. Le registre `framework/agents/registry.json` reste la source de vérité fonctionnelle, indépendamment du nom.

## Suite

Billet **#5** : 3 use cases concrets (from-scratch Insta → Astro, audit projet existant, workflow quotidien) avec commandes complètes et enchaînement détaillé.

Billet **#6** : avantages et inconvénients d'ulk — quand l'utiliser, quand passer son chemin, chiffres mesurés.
