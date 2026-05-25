---
title: Suggestions de polish — pages FR du site ulk.regrets.app
description: Liste de corrections ciblées (typo, ton, exemples, transitions) sur les pages FR existantes.
updated: 2026-05-14
phase: review
tags: [site, polish, fr, review]
status: active
related:
  - "[[site-language-policy]]"
  - "[[CLAUDE.md]]"
---

# Polish — pages FR du site

> Ces suggestions sont des **propositions de retouches** ciblées (typo, ton, exemples, transitions, anglicismes).
> Aucune réécriture demandée. À appliquer en session dédiée, idéalement après validation par Agathe (60) pour l'harmonisation typographique.

## Conventions de cette note

- Format : `<fichier> ligne <N> : « <ancien> » → « <nouveau> » (<raison>)`
- Quand plusieurs lignes sont touchées par la même règle, j'agrège sous `lignes <a>, <b>, <c>`.
- Critères audités : anglicismes, phrases > 30 mots, redondances, exemples obsolètes, tu/vous, accents/ponctuation.

---

## `site/src/pages/cli.astro`

**Constat général** — page récente, bien tenue, ton « vous » implicite (peu de verbes conjugués). Tutoiement absent. Quelques anglicismes mineurs et phrases denses.

| Ligne | Avant | Après | Raison |
|------|-------|-------|--------|
| 28 | « Un `command -v <tool>` est toujours fait avant invocation. » | « Un `command -v <tool>` est toujours effectué avant invocation. » | « fait » → « effectué » (registre soutenu, page technique publique) |
| 34 | « Envoi d\'emails transactionnels » | « Envoi d\'emails transactionnels (Resend) » | précision : la cellule « install » mentionne Resend mais pas le « purpose » |
| 42 | « <code>WebFetch</code> est remplacé partout. » | « <code>WebFetch</code> est remplacé partout par cette pile. » | référer explicitement à la pile décrite juste avant (curl.md/mb/shot-scraper/obscura) |
| 44 | « tout agent qui consulte/cite/extrait une URL · explicite : frodo (62), benjamin (64), agamotto (17) » | « tout agent qui consulte, cite ou extrait une URL · explicite : frodo (62), benjamin (64), agamotto (17) » | virgules > slashs dans la prose française |
| 46 | « Remplace `mcp__chrome-devtools__*` » | « Remplace l\'usage de `mcp__chrome-devtools__*` » | éviter le verbe sans objet, plus naturel |
| 47 | « 5-10× plus rapide que shot-scraper multi » | « 5 à 10 × plus rapide que `shot-scraper multi` » | typographie FR : « 5 à 10 », code-fence sur `shot-scraper multi` |
| 56 | « Hook PreToolUse `rtk-compress.sh` actif en base » | « Hook PreToolUse `rtk-compress.sh` actif par défaut » | « en base » est un raccourci interne — préférer « par défaut » en façade |
| 65 | « Inclus avec Xcode (xcode-select --install) » | « Inclus avec Xcode (`xcode-select --install`) » | code-fence sur la commande |
| 76 | « Apple Intelligence local (macOS 26+) — fichiers courts <4K tokens » | « Apple Intelligence en local (macOS 26+) — fichiers courts (< 4 K tokens) » | « en local » plus naturel, parenthèses pour la condition, espace insécable |
| 77 | « LLM local cross-platform — diffs longs jusqu\'à 128K (gemma3:1b) » | « LLM local multiplateforme — diffs longs jusqu\'à 128 K tokens (gemma3:1b) » | « cross-platform » → « multiplateforme » (anglicisme évitable), unité « tokens » explicite |
| 86 | « JavaScript/TypeScript — lint, typecheck » | « JavaScript/TypeScript — lint, vérification de types » | « typecheck » non standard en FR ; alternative : conserver « typecheck » (jargon dev accepté) — à arbitrer |
| 87 | « Audit performance et a11y web (Core Web Vitals) » | « Audit performance et accessibilité web (Core Web Vitals) » | « a11y » est un acronyme — préférer « accessibilité » dans la prose (a11y reste dans les noms d\'agents) |
| 96 | « Vault Obsidian headless — lecture/écriture spec, todo, mémoire (CLI-first) » | « Vault Obsidian sans application — lecture/écriture spec, todo, mémoire (priorité CLI) » | « headless » trop technique pour cette page ; « CLI-first » → « priorité CLI » (mieux pour une page publique) |
| 97 | « Kanban git-natif agent-first — backlog/ cards, dojo scheduler, faru dispatch (opt-in --with-faru) » | « Kanban git-natif orienté agents — cartes `docs/backlog/`, dojo scheduler, dispatch (opt-in `--with-faru`) » | « agent-first » → « orienté agents » ; « backlog/ cards » imprécis |
| 138 | « Outils en ligne de commande utilisés par les agents. Règle de priorité : CLI disponible → CLI (zéro token). » | « Outils en ligne de commande utilisés par les agents. Règle de priorité : CLI disponible → la CLI est utilisée (zéro token). » | éviter la répétition « CLI → CLI », clarifier la flèche |
| 155 | « <strong>CLI dispo</strong> » | « <strong>CLI disponible</strong> » | « dispo » familier — page publique |
| 156 | « <em>Coût : 0 token (la CLI ne consomme pas de contexte Claude).</em> » | « <em>Coût : 0 token — la CLI ne consomme pas de contexte Claude.</em> » | tiret plutôt que parenthèses, plus lisible |

**Redondance** — lignes 138-139 et 153-168 : la règle « CLI > MCP > informer » est énoncée deux fois (header + section « ★ Règle CLI > MCP > informer »). Garder les deux est OK (ancre + détail), mais alléger le header à 2 phrases.

---

## `site/src/pages/skills.astro`

**Constat général** — bien structuré, peu de prose, mais quelques anglicismes et chiffres en EN (« 7 skills », ok ; ailleurs).

| Ligne | Avant | Après | Raison |
|------|-------|-------|--------|
| 31 | « Skills officielles Figma, bundlées. Lecture de fichiers Figma, extraction de tokens, génération de code, mapping Code Connect. » | « Skills officielles Figma, fournies par défaut. Lecture de fichiers Figma, extraction de tokens, génération de code, mapping vers Code Connect. » | « bundlées » → « fournies par défaut » (anglicisme) ; « mapping Code Connect » ambigu → « mapping vers Code Connect » |
| 48 | « Skills Swift bundlées. SwiftUI, SwiftData, Concurrency, Testing, Accessibilité, Architecture, Sécurité. » | « Skills Swift fournies par défaut : SwiftUI, SwiftData, Concurrency, Testing, Accessibilité, Architecture, Sécurité. » | idem ; deux-points plutôt que point pour annoncer la liste |
| 53 | « SwiftUI moderne — animations, layout, performance » | « SwiftUI moderne — animations, mise en page, performance » | « layout » → « mise en page » dans la prose (le mot reste dans les noms de skills) |
| 65 | « Skills Flutter bundlées. Tests + sécurité OWASP Mobile. » | « Skills Flutter fournies par défaut. Tests et sécurité OWASP Mobile. » | « + » → « et » dans la prose ; « bundlées » → « fournies par défaut » |
| 77 | « Audits du contexte de la session Claude Code. Score de santé, détection du token waste, navigation symboles, diagrammes d\'architecture. » | « Audits du contexte de la session Claude Code : score de santé, détection des tokens gaspillés, navigation des symboles, diagrammes d\'architecture. » | « token waste » → « tokens gaspillés » ; « navigation symboles » → « navigation des symboles » (article manquant) ; deux-points |
| 82 | « Health score 0-100 — détecte MCP inutiles, CLAUDE.md bloaté, skills surdimensionnées » | « Score de santé 0-100 — détecte les MCP inutiles, un CLAUDE.md surchargé, les skills surdimensionnées » | « Health score » → « Score de santé » ; « bloaté » familier → « surchargé » ; articles |
| 83 | « Navigation LSP TS/JS — économie -40 à -74% tokens sur fichiers > 150L (prereq: typescript-language-server) » | « Navigation LSP TypeScript/JavaScript — économie de 40 à 74 % de tokens sur fichiers > 150 lignes (prérequis : `typescript-language-server`) » | « TS/JS » → « TypeScript/JavaScript » (page publique) ; « -X%-Y% » → « de X à Y % » ; « prereq » → « prérequis » ; espaces FR |
| 89 | « Skills design optionnelles, à activer explicitement à l\'install. » | « Skills design optionnelles, à activer explicitement à l\'installation. » | « install » (substantif) → « installation » |
| 95 | « Génère un design language complet (tokens + composants + previews) à partir d\'une marque, URL ou screenshots — utilisé par Stark (58) » | « Génère un design language complet (tokens, composants, aperçus) à partir d\'une marque, d\'une URL ou de captures d\'écran — utilisé par Stark (58) » | « previews » → « aperçus » ; « screenshots » → « captures d\'écran » ; coordination |
| 98 | « AppIcon.appiconset natif iOS/macOS via SnapAI (~$0.04/img, iOS 26 Liquid Glass) » | « AppIcon.appiconset natif iOS/macOS via SnapAI (~$0,04/image, iOS 26 Liquid Glass) » | virgule décimale FR ; « img » → « image » |
| 105 | « Skills accessibilité (RAWeb / RAAM) — référentiels français. » | « Skills accessibilité (RAWeb et RAAM) — référentiels français. » | slash → « et » |
| 118 | « Base canonique pour la doc ulk — specs, todo, vault knowledge. Bundlées par défaut depuis 2026-04-29. » | « Base canonique pour la documentation ulk — specs, todo, vault de connaissances. Fournies par défaut depuis 2026-04-29. » | « doc » familier → « documentation » ; « vault knowledge » → « vault de connaissances » ; « bundlées » → « fournies » |
| 133 | « Skills d\'optimisation du flux de travail agent — réduction tokens, audit dette technique, mémoire SQLite, génération de documents pro. » | « Skills d\'optimisation du travail des agents — réduction des tokens, audit de dette technique, mémoire SQLite, génération de documents professionnels. » | « flux de travail agent » → « travail des agents » (plus lisible) ; articles ; « pro » → « professionnels » |
| 138 | « Mode output télégraphique — −79% tokens rapports agents (2b3, ci-guard) ; règle : clean → caveman, bloquant/sécurité → normal » | « Mode de sortie télégraphique — −79 % de tokens sur les rapports d\'agents (2b3, ci-guard). Règle : clean → caveman ; bloquant/sécurité → normal » | « output » → « sortie » ; espace avant `%` ; phrase coupée par un point |
| 159 | « Skills Claude Code embarquées par ulk. Les bundlées s\'installent automatiquement (<code>./install.sh</code>), les opt-in nécessitent un flag explicite. Toutes vivent sous <code>~/.claude/skills/</code>. » | « Skills Claude Code embarquées par ulk. Les skills fournies par défaut s\'installent automatiquement (<code>./install.sh</code>) ; les skills opt-in nécessitent un flag explicite. Toutes vivent sous <code>~/.claude/skills/</code>. » | clarté : « les bundlées » sans antécédent direct ; point-virgule entre les deux propositions |
| 166 | « <Badge tone="muted">{totalBundled} bundlées</Badge> » | « <Badge tone="muted">{totalBundled} par défaut</Badge> » | cohérence terminologique : « bundlées » → « par défaut » partout |

**Redondance** — chaque groupe répète l\'install dans `skill-group__install` ET dans le titre. OK structurellement, mais l\'install pourrait être éclipsée pour les groupes « par défaut » (ligne 182-185).

---

## `site/src/pages/ia.astro`

**Constat général** — page riche, plusieurs anglicismes, ton « vous » implicite, quelques phrases longues. Très bien structurée.

| Ligne | Avant | Après | Raison |
|------|-------|-------|--------|
| 19 | « ulk repose sur Claude, mais délègue les micro-tâches répétitives à un LLM local quand c\'est possible. » | « ulk repose sur Claude, mais délègue les micro-tâches répétitives à un LLM local lorsque c\'est possible. » | « quand » → « lorsque » (registre prose publique) |
| 20 | « Moins de tokens, moins de latence, vie privée préservée. Voici la stratégie complète. » | « Moins de tokens, moins de latence, vie privée préservée. » | la phrase « Voici la stratégie complète » est creuse — suite enchaîne d\'elle-même |
| 36 | « Trois layers, un principe : <strong>déléguer ce qui peut l\'être à un LLM local, garder Claude pour le raisonnement</strong>. » | « Trois couches, un principe : <strong>déléguer ce qui peut l\'être à un LLM local, garder Claude pour le raisonnement</strong>. » | « layers » → « couches » (anglicisme évitable, contexte clair) |
| 49 | « Modèles utilisés : <code>opus</code> pour l\'orchestration et l\'analyse complexe, <code>sonnet</code> pour les tâches focalisées. » | « Modèles utilisés : <code>opus</code> pour l\'orchestration et l\'analyse complexe, <code>sonnet</code> pour les tâches ciblées. » | « focalisées » correct mais « ciblées » plus courant en FR |
| 54 | « Capacité <strong>vision multimodale</strong> (lecture d\'images / screenshots) » | « Capacité <strong>vision multimodale</strong> (lecture d\'images et de captures d\'écran) » | « screenshots » → « captures d\'écran » ; slash → « et de » |
| 67 | « Idéal pour les fichiers courts (<4K tokens) où la latence compte. » | « Idéal pour les fichiers courts (< 4 K tokens) lorsque la latence compte. » | espacement maths ; « où » impropre ici (temporel) → « lorsque » |
| 84 | « Google Gemma 3 1B servi via <code>ollama</code>. 128K de contexte — peut avaler un diff complet. » | « Google Gemma 3 1B servi via <code>ollama</code>. 128 K tokens de contexte — capable d\'avaler un diff complet. » | espace insécable + unité « tokens » ; « peut avaler » → « capable d\'avaler » (verbe au lieu de modal vague) |
| 102 | « Les agents <strong>godspeed (00)</strong> et <strong>2b3 (08)</strong> sont les seuls à invoquer le LLM local — les autres restent sur Claude. Si aucun LLM local n\'est dispo, fallback Claude transparent. » | « Les agents <strong>godspeed (00)</strong> et <strong>2b3 (08)</strong> sont les seuls à invoquer le LLM local ; les autres restent sur Claude. Si aucun LLM local n\'est disponible, le fallback vers Claude est transparent. » | tiret → point-virgule ; « dispo » → « disponible » ; phrase nominale → phrase complète |
| 117 | « <td>Fichier &lt; 200 lignes</td> » | « <td>Fichier de moins de 200 lignes</td> » | comparateur en prose plus lisible |
| 118 | « <td><code>apfel</code> si dispo, sinon <code>ollama</code>, sinon Claude</td> » | « <td><code>apfel</code> si disponible, sinon <code>ollama</code>, sinon Claude</td> » | « dispo » familier |
| 122 | « <code>ollama</code> (128K ctx) — sinon Claude » | « <code>ollama</code> (128 K de contexte) — sinon Claude » | espace insécable ; « ctx » abréviation interne |
| 131 | « <td>Lire un screenshot, une maquette</td> » | « <td>Lire une capture d\'écran, une maquette</td> » | « screenshot » → « capture d\'écran » |
| 156 | « Scraper N URLs en parallèle, exécuter du JS, ouvrir un serveur CDP » | « Scraper N URLs en parallèle, exécuter du JavaScript, ouvrir un serveur CDP » | « JS » → « JavaScript » (page publique) |
| 158 | « <code>obscura</code> (Rust, 5-10× plus rapide) » | « <code>obscura</code> (Rust, 5 à 10 × plus rapide) » | typographie FR |
| 173 | « « Vision » couvre deux choses différentes dans ulk : » | « Dans ulk, « Vision » désigne deux choses distinctes : » | reformulation plus directe |
| 184 | « Claude lit nativement les images. Les agents l\'exploitent pour : » | « Claude lit nativement les images. Les agents en tirent parti pour : » | « l\'exploitent » correct mais « en tirent parti » plus naturel |
| 207 | « Agent dédié à l\'audit du codebase. Pas de rapport avec la vision multimodale — c\'est un choix de nom historique. » | « Agent dédié à l\'audit du codebase. Aucun rapport avec la vision multimodale — c\'est un choix de nom historique. » | « Pas de rapport » → « Aucun rapport » (forme négative complète, plus soutenue) |
| 223 | « Volontairement restreint à deux agents, pour éviter une cascade de délégations imprévisible. » | « Volontairement restreint à deux agents pour éviter une cascade de délégations imprévisible. » | virgule superflue avant « pour » |
| 232 | « Évite de charger Claude avec une lecture exhaustive du projet. » | « Évite de saturer Claude avec une lecture exhaustive du projet. » | « charger » → « saturer » (plus précis, sujet performance/contexte) |
| 261-267 | block Auto Dream — entièrement OK | (rien) | bloc bien rédigé, exemples corrects |
| 294 | « DB locale : <code>~/.claude/state/context-mode.sqlite</code> » | « Base locale : <code>~/.claude/state/context-mode.sqlite</code> » | « DB » → « Base » dans la prose (l\'extension `.sqlite` suffit pour la technicité) |
| 322 | « Cas d\'usage : audits planifiés, CI guard sur check_run failed, capture mémoire quotidienne » | « Cas d\'usage : audits planifiés, CI guard sur `check_run` en échec, capture mémoire quotidienne » | « failed » → « en échec » ; code-fence sur l\'event |
| 351 | « Sans configuration supplémentaire : godspeed et 2b3 détectent automatiquement la présence de chaque LLM et choisissent le bon. Si aucun n\'est dispo, Claude prend le relais. » | « Sans configuration supplémentaire : godspeed et 2b3 détectent automatiquement la présence de chaque LLM et choisissent le bon. Si aucun n\'est disponible, Claude prend le relais. » | « dispo » familier |
| 365 | « Les micro-tâches (commit messages, scan de fichiers) représentent ~30 % des appels en checkpoint. Délégués localement, ils tombent à <strong>0 token</strong>. » | « Les micro-tâches (messages de commit, scan de fichiers) représentent ~30 % des appels en phase de checkpoint. Délégués localement, elles tombent à <strong>0 token</strong>. » | « commit messages » → « messages de commit » ; accord « elles » (les micro-tâches sont féminines) |
| 372 | « Un appel apfel local : ~200 ms. Un appel Claude : 1-3 s. Sur 14 fichiers à scanner, la différence se compte en dizaines de secondes par session. » | « Un appel `apfel` local : ~200 ms. Un appel Claude : 1 à 3 s. Sur 14 fichiers à scanner, la différence se compte en dizaines de secondes par session. » | code-fence sur `apfel` ; « 1-3 s » → « 1 à 3 s » |
| 379 | « Le code modifié contient parfois des secrets, des données client, des configs sensibles. » | « Le code modifié contient parfois des secrets, des données client, des configurations sensibles. » | « configs » familier → « configurations » |

**Redondance** — la phrase « Si aucun LLM local : fallback Claude transparent » apparaît lignes 102, 234 et 351. Garder une seule occurrence (la 234, dans le paragraphe sur les agents délégant) suffit.

---

## `site/src/pages/credits.astro`

**Cas particulier** — la page est entièrement en **anglais**. Décision (voir `site-language-policy.md`) : conserver les descriptions techniques d\'origine en anglais (elles paraphrasent les README upstream) mais traduire le **cadrage** (intro + section PRINCIPLES + section REPORTING). Ce n\'est pas du « polish » au sens strict — à traiter dans la session de traduction dédiée.

Aucune suggestion de polish ici.

---

## `site/src/pages/use-cases/index.astro`

**Constat général** — page courte (cadrage + grille). Manque les accents dans les chaînes du `description=` et de la prose.

| Ligne | Avant | Après | Raison |
|------|-------|-------|--------|
| 68 | « 39 scenarios concrets d\'utilisation des agents ulk, regroupes par domaine. » | « 39 scénarios concrets d\'utilisation des agents ulk, regroupés par domaine. » | accents manquants : « scénarios », « regroupés » |
| 75-78 | « Catalogue exhaustif de scenarios concrets d\'utilisation du toolkit. Chaque fiche comprend contexte, prerequis, etapes, exemple de sortie, variantes, agents enchaines et troubleshooting. Source depuis <code>docs/13-guides/use-cases/</code>. Cliquez sur une card pour voir les details. » | « Catalogue exhaustif de scénarios concrets d\'utilisation du toolkit. Chaque fiche comprend contexte, prérequis, étapes, exemple de sortie, variantes, agents enchaînés et dépannage. Source : <code>docs/13-guides/use-cases/</code>. Cliquez sur une carte pour voir les détails. » | accents manquants partout ; « troubleshooting » → « dépannage » ; « card » → « carte » ; « details » → « détails » ; « depuis » → « : » (plus direct) |
| 143 | « <strong>Mis a jour :</strong> » | « <strong>Mis à jour :</strong> » | accent manquant sur « à » |
| 148 | « Lire la fiche complete → » | « Lire la fiche complète → » | accent manquant |

**Note** — il est probable que ces accents soient absents pour éviter des problèmes d\'encodage dans un attribut `data-*`. Vérifier que le passage à du texte avec accents ne casse pas les `data-attributes` du modal (le code utilise `card.dataset.title`, donc le HTML attribute serialization gère les UTF-8 correctement — pas de risque).

---

## Synthèse

| Page | Sévérité | Nb suggestions | Effort estimé |
|------|----------|---------------|---------------|
| `cli.astro` | Faible | 16 | 30 min |
| `skills.astro` | Faible–Moyenne | 16 | 30 min |
| `ia.astro` | Moyenne | 18 | 45 min |
| `credits.astro` | — (cas spécial) | 0 polish | session traduction |
| `use-cases/index.astro` | Moyenne (accents !) | 4 (mais critiques) | 10 min |

**Priorité d\'application** :

1. `use-cases/index.astro` — accents manquants visibles publiquement, critique.
2. `ia.astro` — page la plus exposée techniquement.
3. `skills.astro` + `cli.astro` — anglicismes mineurs.

À appliquer dans une session dédiée (Règle 2 — `/clear` entre les tâches).
